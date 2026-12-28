package transfer

import (
	"context"
	"errors"
	"fmt"
	"io"
	"jade/internal/apperr"
	"jade/internal/constant"
	"jade/internal/jade/dao"
	"jade/internal/jade/repository"
	"jade/internal/jade/service/download"
	"jade/internal/jade/service/setting"
	"net/http"
	"os"
	"strings"
	"sync"
)

var _ download.TransferStrategy = (*SegmentedTransfer)(nil)

type SegmentedTransfer struct {
	client         *http.Client
	repo           repository.DownloadRepository
	settingManager setting.Reader
	fileManager    download.FileManager
	speedLimiter   *download.SpeedLimiter
}

func NewSegmentedTransfer(
	client *http.Client,
	repo repository.DownloadRepository,
	settingManager setting.Reader,
	fileManager download.FileManager,
	speedLimiter *download.SpeedLimiter,
) *SegmentedTransfer {
	return &SegmentedTransfer{
		client:         client,
		repo:           repo,
		settingManager: settingManager,
		fileManager:    fileManager,
		speedLimiter:   speedLimiter,
	}
}

func (t *SegmentedTransfer) Execute(ctx context.Context, req download.TransferRequest) error {
	record := req.Record
	file, err := t.openFile(record)
	if err != nil {
		return err
	}
	defer file.Close()

	newFile := record.TempPath == ""
	if newFile {
		record.TempPath = file.Name()
		if err := t.repo.UpdateHistory(ctx, record); err != nil {
			return err
		}
		if err := file.Truncate(record.TotalBytes); err != nil {
			return fmt.Errorf("truncate file: %w", err)
		}
	}

	segments, err := t.repo.GetDownloadSegments(ctx, record.ID)
	if err != nil {
		return err
	}
	if len(segments) == 0 {
		segments, err = t.initializeSegments(ctx, record)
		if err != nil {
			return err
		}
	}

	// preserve the original context to differentiate
	// user interrupt and internal failure
	parentCtx := ctx
	workerCtx, cancel := context.WithCancel(parentCtx)
	defer cancel()

	errCh := make(chan error, len(segments))

	var wg sync.WaitGroup

	for _, segment := range segments {
		wg.Add(1)

		go func(segment *dao.DownloadSegment) {
			defer wg.Done()

			if err := t.downloadSegment(workerCtx, req, file, segment); err != nil {
				if !errors.Is(err, context.Canceled) {
					segment.Status = constant.DownloadStatusFailed
					segment.LastError = err.Error()
				}
				persistCtx := context.WithoutCancel(workerCtx)
				_ = t.repo.UpdateSegment(persistCtx, segment)

				errCh <- err
				cancel()
			}
		}(segment)
	}

	wg.Wait()
	close(errCh)

	var firstErr error
	for err := range errCh {
		if err == nil || errors.Is(err, context.Canceled) {
			continue
		}
		if firstErr == nil {
			firstErr = err
		}
	}

	// user interrupt
	if parentCtx.Err() != nil {
		return context.Canceled
	}

	// a segment failure
	if firstErr != nil {
		return fmt.Errorf("download segment failed: %w", firstErr)
	}

	var total int64
	for _, segment := range segments {
		total += segment.DownloadedBytes
	}
	record.DownloadedBytes = total
	if record.TotalBytes <= 0 {
		record.TotalBytes = total
	} else if record.DownloadedBytes > record.TotalBytes {
		record.DownloadedBytes = record.TotalBytes
	}

	if err := t.fileManager.Sync(file); err != nil {
		return fmt.Errorf("sync downloaded file: %w", err)
	}

	return nil
}

func (t *SegmentedTransfer) openFile(record *dao.Download) (*os.File, error) {
	if record.TempPath != "" {
		file, err := os.OpenFile(record.TempPath, os.O_RDWR, 0644)
		if os.IsNotExist(err) {
			return nil, apperr.New(apperr.CodeTempFileMissing, fmt.Sprintf("temporary file missing for download %s", record.ID))
		}
		return file, err
	}
	return t.fileManager.Create(record.FileName, record.DestinationPath)
}

func (t *SegmentedTransfer) initializeSegments(ctx context.Context, record *dao.Download) ([]*dao.DownloadSegment, error) {
	maxConns := int64(t.settingManager.GetSetting().Network.MaxConnections)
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
	if err := t.repo.InsertSegment(ctx, segments); err != nil {
		return nil, fmt.Errorf("insert download segments: %w", err)
	}
	return segments, nil
}

func (t *SegmentedTransfer) downloadSegment(ctx context.Context, req download.TransferRequest, file *os.File, segment *dao.DownloadSegment) error {
	remainingStart := segment.StartByte + segment.DownloadedBytes
	remainingSize := segment.EndByte - remainingStart + 1
	if remainingSize <= 0 {
		segment.Status = constant.DownloadStatusCompleted
		segment.CompletedAt = dao.NewNullUnixMilliTimeNow()
		return t.repo.UpdateSegment(context.WithoutCancel(ctx), segment)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodGet, req.Record.URL, nil)
	if err != nil {
		return fmt.Errorf("create segment request: %w", err)
	}
	httpReq.Header.Set(constant.HeaderRange, fmt.Sprintf("bytes=%d-%d", remainingStart, segment.EndByte))
	httpReq.Header.Set(constant.HeaderAcceptEncoding, "identity")

	resp, err := t.client.Do(httpReq)
	if err != nil {
		return fmt.Errorf("segment GET: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusPartialContent {
		return fmt.Errorf("segment status: %d", resp.StatusCode)
	}

	expectedRange := fmt.Sprintf("bytes %d-%d/%d", remainingStart, segment.EndByte, req.Record.TotalBytes)
	if strings.TrimSpace(resp.Header.Get(constant.HeaderContentRange)) != expectedRange {
		return fmt.Errorf("unexpected Content-Range: got %q", resp.Header.Get(constant.HeaderContentRange))
	}

	pw := download.NewProgressWriter(file, remainingStart)
	pw.OnWrite = req.OnProgress
	limitedBody := download.NewLimitedReader(ctx, io.LimitReader(resp.Body, remainingSize), t.speedLimiter)
	_, err = io.Copy(pw, limitedBody)
	segment.DownloadedBytes += pw.Written
	if updateErr := t.repo.UpdateSegment(context.WithoutCancel(ctx), segment); updateErr != nil {
		return fmt.Errorf("update segment: %w", updateErr)
	}
	if err != nil {
		return fmt.Errorf("copy segment: %w", err)
	}
	if pw.Written != remainingSize {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		return fmt.Errorf("incomplete segment: %d of %d", pw.Written, remainingSize)
	}

	segment.Status = constant.DownloadStatusCompleted
	segment.CompletedAt = dao.NewNullUnixMilliTimeNow()
	return t.repo.UpdateSegment(context.WithoutCancel(ctx), segment)
}
