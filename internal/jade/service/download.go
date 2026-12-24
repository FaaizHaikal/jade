package service

import (
	"context"
	"fmt"
	"io"
	"jade/internal/constant"
	"jade/internal/jade/dao"
	"jade/internal/jade/dto/message"
	"jade/internal/jade/dto/request"
	"jade/internal/jade/dto/response"
	"jade/internal/jade/repository"
	"jade/internal/jade/service/download"
	"jade/internal/jade/service/event/producer"
	"jade/internal/jade/service/state"
	"jade/internal/jade/validation"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

const (
	DefaultTimeout          = time.Second * 30
	DefaultDownloadFileName = "download"
)

type DownloadService struct {
	client *http.Client

	state                  *state.State
	repo                   repository.DownloadRepository
	activeDownloadProducer *producer.ActiveDownloadProducer
}

func NewDownloadService(state *state.State, repo repository.DownloadRepository,
	activeDownloadProducer *producer.ActiveDownloadProducer,
) (*DownloadService, error) {
	return &DownloadService{
		client: &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 16,
				MaxConnsPerHost:     16,
				IdleConnTimeout:     DefaultTimeout,
			},
		},
		state:                  state,
		repo:                   repo,
		activeDownloadProducer: activeDownloadProducer,
	}, nil
}

// Get paginated download list
func (s *DownloadService) GetDownloadList(ctx context.Context, req *request.ListQuery) (response.Page[response.Download], error) {
	validation.NormalizePageSize(req)

	downloads, total, err := s.repo.GetDownloadList(ctx, req)
	if err != nil {
		return response.Page[response.Download]{}, err
	}

	n := len(downloads)
	items := make([]response.Download, n)
	for i, download := range downloads {
		items[i] = composeDownload(download)
	}

	return response.NewPage(items, req.Page, req.Size, total), nil
}

// Probe the server to get file metadata
func (s *DownloadService) ProbeMetadata(ctx context.Context, rawUrl string) (*response.ProbeMetadataResult, error) {
	parsedUrl, err := download.ParseURL(rawUrl)
	if err != nil {
		return nil, err
	}

	// default response if failed to probe server
	fileName := download.ResolveFileName(nil, parsedUrl, DefaultDownloadFileName)
	result := &response.ProbeMetadataResult{
		FileName:        fileName,
		Category:        download.DetectCategory(fileName),
		DestinationPath: s.state.GetDownloadPath(),
		TotalBytes:      0,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, parsedUrl.String(), nil)
	if err != nil {
		return result, nil
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return result, nil
	}

	if resp.StatusCode >= 400 {
		return result, nil
	}

	fileName = download.ResolveFileName(resp, parsedUrl, DefaultDownloadFileName)
	result.FileName = fileName
	result.Category = download.DetectCategory(fileName)
	result.TotalBytes = resp.ContentLength

	return result, nil
}

// Download file
func (s *DownloadService) DownloadURL(ctx context.Context, req *request.AddDownload) error {
	if !req.Category.Valid() {
		req.Category = download.DetectCategory(req.FileName)
	}

	record := &dao.Download{
		ID:              uuid.New().String(),
		URL:             req.URL,
		FileName:        req.FileName,
		Category:        req.Category,
		DestinationPath: req.DestinationPath,
		Status:          constant.DownloadStatusQueued,
		CreatedAt:       dao.NewUnixMilliTimeNow(),
	}
	err := s.repo.InsertHistory(ctx, record)
	if err != nil {
		return fmt.Errorf("failed to insert history: %w", err)
	}

	go s.executeDownload(record)

	return nil
}

func (s *DownloadService) executeDownload(record *dao.Download) {
	ctx := context.Background()
	record.Status = constant.DownloadStatusDownloading
	if err := s.repo.UpdateHistory(ctx, record); err != nil {
		log.Printf("update download status: %v", err)
		return
	}

	s.activeDownloadProducer.Register(message.ActiveDownload{
		ID:              record.ID,
		Status:          constant.DownloadStatusDownloading,
		TotalBytes:      record.TotalBytes,
		DownloadedBytes: record.DownloadedBytes,
	})

	err := s.runDownload(ctx, record)
	if err != nil {
		record.Status = constant.DownloadStatusFailed
		record.LastError = err.Error()
		log.Printf("download %s failed: %v", record.ID, err)
	} else {
		record.Status = constant.DownloadStatusCompleted
		record.CompletedAt = dao.NewNullUnixMilliTimeNow()
	}

	s.activeDownloadProducer.Register(message.ActiveDownload{
		ID:              record.ID,
		Status:          record.Status,
		DownloadedBytes: record.DownloadedBytes,
		TotalBytes:      record.TotalBytes,
	})

	s.activeDownloadProducer.Emit()
	s.activeDownloadProducer.Delete(record.ID)

	if updateErr := s.repo.UpdateHistory(ctx, record); updateErr != nil {
		log.Printf("update download history: %v", updateErr)
	}
}

func (s *DownloadService) runDownload(ctx context.Context, record *dao.Download) error {
	parsedUrl, err := download.ParseURL(record.URL)
	if err != nil {
		return err
	}

	resp, err := s.probeServer(ctx, parsedUrl.String())
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	totalBytes, err := download.ParseContentRange(resp.Header.Get(constant.HeaderContentRange))
	if err != nil {
		return fmt.Errorf("parse content range: %w", err)
	}

	record.TotalBytes = totalBytes
	record.ContentType = resp.Header.Get(constant.HeaderContentType)
	record.ETag = resp.Header.Get(constant.HeaderEtag)
	record.SupportsRanges = resp.StatusCode == http.StatusPartialContent
	if record.FileName == "" {
		record.FileName = download.ResolveFileName(resp, parsedUrl, DefaultDownloadFileName)
	}

	s.activeDownloadProducer.Register(message.ActiveDownload{
		ID:              record.ID,
		Status:          record.Status,
		DownloadedBytes: record.DownloadedBytes,
		TotalBytes:      record.TotalBytes,
	})

	err = s.repo.UpdateHistory(ctx, record)
	if err != nil {
		return fmt.Errorf("failed to update history: %w", err)
	}

	switch resp.StatusCode {
	case http.StatusPartialContent:
		return s.segmentedDownloadStream(ctx, record, parsedUrl.String())
	case http.StatusOK:
		return s.singleDownloadStream(record, resp)
	default:
		return fmt.Errorf("probe server unexpected status code: %d", resp.StatusCode)
	}
}

// probe server to determine whether it supports range requests
func (s *DownloadService) probeServer(ctx context.Context, url string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("create probe server request: %w", err)
	}
	req.Header.Set(constant.HeaderRange, "bytes=0-0")
	req.Header.Set(constant.HeaderAcceptEncoding, "identity")

	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("probe server: %w", err)
	}

	return resp, nil
}

// download file with multiple concurrent connections
func (s *DownloadService) segmentedDownloadStream(ctx context.Context, record *dao.Download, parsedUrl string) error {
	file, err := download.CreateFile(record.FileName, record.DestinationPath)
	if err != nil {
		return err
	}
	defer file.Close()

	filePath := file.Name()
	if err := file.Truncate(record.TotalBytes); err != nil {
		_ = os.Remove(filePath)
		return fmt.Errorf("truncate file: %w", err)
	}

	maxConns := int64(s.state.GetSetting().Network.MaxConnections)
	conns := min(record.TotalBytes, maxConns)
	if conns == 0 {
		conns = 1
	}

	segments := make([]*dao.DownloadSegment, conns)
	for i := range conns {
		start := i * record.TotalBytes / conns
		end := (i+1)*record.TotalBytes/conns - 1

		segments[i] = &dao.DownloadSegment{
			DownloadID:      record.ID,
			Index:           int(i),
			StartByte:       start,
			EndByte:         end,
			DownloadedBytes: 0,
			Status:          constant.DownloadStatusQueued,
			CreatedAt:       dao.NewUnixMilliTimeNow(),
		}
	}
	if err := s.repo.InsertSegment(ctx, segments); err != nil {
		_ = os.Remove(filePath)
		return fmt.Errorf("insert download segments: %w", err)
	}

	var wg sync.WaitGroup
	errCh := make(chan error, conns)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	for _, segment := range segments {
		wg.Add(1)
		// TODO: persist segment progress for pause/resume feature
		go func(segment *dao.DownloadSegment) {
			defer wg.Done()

			if err := s.downloadSegment(ctx, record.ID, parsedUrl, file, segment, record.TotalBytes); err != nil {
				segment.Status = constant.DownloadStatusFailed
				segment.LastError = err.Error()
				_ = s.repo.UpdateSegment(ctx, segment)
				errCh <- err
				cancel()
				return
			}

			segment.Status = constant.DownloadStatusCompleted
			segment.CompletedAt = dao.NewNullUnixMilliTimeNow()
			if err := s.repo.UpdateSegment(ctx, segment); err != nil {
				errCh <- fmt.Errorf("update segment: %w", err)
			}
		}(segment)
	}

	wg.Wait()
	close(errCh)

	if err, ok := <-errCh; ok {
		_ = os.Remove(filePath)
		return fmt.Errorf("download segment failed: %w", err)
	}

	if err := file.Sync(); err != nil {
		_ = os.Remove(filePath)
		return fmt.Errorf("sync downloaded file: %w", err)
	}

	return nil
}

// download target file with range bytes
func (s *DownloadService) downloadSegment(ctx context.Context, downloadId, url string, file *os.File, seg *dao.DownloadSegment, totalBytes int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("create segment request: %w", err)
	}
	req.Header.Set(constant.HeaderRange, fmt.Sprintf("bytes=%d-%d", seg.StartByte, seg.EndByte))
	req.Header.Set(constant.HeaderAcceptEncoding, "identity")

	resp, err := s.client.Do(req)
	if err != nil {
		return fmt.Errorf("segment GET: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("segment status: %d", resp.StatusCode)
	}

	expectedRange := fmt.Sprintf("bytes %d-%d/%d", seg.StartByte, seg.EndByte, totalBytes)
	if strings.TrimSpace(resp.Header.Get(constant.HeaderContentRange)) != expectedRange {
		return fmt.Errorf("unexpected Content-Range: got %q", resp.Header.Get("Content-Range"))
	}

	expectedSize := seg.EndByte - seg.StartByte + 1

	pw := download.NewProgressWriter(file, seg.StartByte)
	pw.OnWrite = func(n int64) {
		s.activeDownloadProducer.AddDownloadedBytes(downloadId, n)
	}
	limitedBody := io.LimitReader(resp.Body, expectedSize)

	_, err = io.Copy(pw, limitedBody)
	seg.DownloadedBytes = pw.Written

	if err != nil {
		return fmt.Errorf("copy segment: %w", err)
	}
	if pw.Written != expectedSize {
		return fmt.Errorf("incomplete segment: %d of %d", pw.Written, expectedSize)
	}
	return nil
}

// singleDownloadStream only creates file since download already happened in probeServer
func (s *DownloadService) singleDownloadStream(record *dao.Download, probeResp *http.Response) error {
	file, err := download.CreateFile(record.FileName, record.DestinationPath)
	if err != nil {
		return err
	}
	defer file.Close()

	pw := download.NewProgressWriter(file, 0)
	pw.OnWrite = func(n int64) {
		s.activeDownloadProducer.AddDownloadedBytes(record.ID, n)
	}
	_, err = io.Copy(pw, probeResp.Body)
	record.DownloadedBytes = pw.Written

	if err != nil {
		_ = os.Remove(file.Name())
		return fmt.Errorf("copy response body: %w", err)
	}

	if err := file.Sync(); err != nil {
		_ = os.Remove(file.Name())
		return fmt.Errorf("sync: %w", err)
	}
	return nil
}

func composeDownload(d *dao.Download) response.Download {
	return response.Download{
		ID:              d.ID,
		URL:             d.URL,
		FileName:        d.FileName,
		Status:          d.Status,
		Category:        d.Category,
		DestinationPath: d.DestinationPath,
		LastError:       d.LastError,
		CreatedAt:       d.CreatedAt.Time,
		CompletedAt:     d.CompletedAt.Ptr(),
		TotalBytes:      d.TotalBytes,
		DownloadedBytes: d.DownloadedBytes,
	}
}
