package service

import (
	"context"
	"jade/internal/constant"
	"jade/internal/jade/dao"
	"jade/internal/jade/dto/request"
	"jade/internal/jade/dto/response"
	"jade/internal/jade/repository"
	downloadpkg "jade/internal/jade/service/download"
	"jade/internal/jade/service/download/transfer"
	"jade/internal/jade/service/event/producer"
	"jade/internal/jade/service/setting"
	"jade/internal/jade/validation"
	"jade/internal/logging"
	"net"
	"net/http"
	"time"

	"github.com/google/uuid"
)

type DownloadService struct {
	client          *http.Client
	settingManager  setting.Reader
	repo            repository.DownloadRepository
	downloadManager *downloadpkg.DownloadManager
}

func NewDownloadService(
	ctx context.Context,
	settingManager setting.Reader,
	repo repository.DownloadRepository,
	activeDownloadProducer *producer.ActiveDownloadProducer,
	notifier DownloadNotifier,
) (*DownloadService, error) {
	client := &http.Client{
		Transport: &http.Transport{
			Proxy: http.ProxyFromEnvironment,
			DialContext: (&net.Dialer{
				Timeout:   30 * time.Second,
				KeepAlive: 30 * time.Second,
			}).DialContext,
			MaxIdleConns:          100,
			MaxIdleConnsPerHost:   32,
			MaxConnsPerHost:       32,
			IdleConnTimeout:       30 * time.Second,
			TLSHandshakeTimeout:   10 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
			ForceAttemptHTTP2:     false,
			DisableCompression:    true,
		},
	}

	fileManager := &downloadpkg.LocalFileManager{}
	speedLimiter := downloadpkg.NewSpeedLimiter(settingManager)
	single := transfer.NewSingleTransfer(client, repo, fileManager, speedLimiter)
	segmented := transfer.NewSegmentedTransfer(client, repo, settingManager, fileManager, speedLimiter)
	downloadManager := downloadpkg.NewDownloadManager(
		client,
		repo,
		activeDownloadProducer,
		fileManager,
		single,
		segmented,
		settingManager,
	)
	downloadManager.SetDownloadNotifier(notifier)
	if err := downloadManager.Initialize(context.WithoutCancel(ctx)); err != nil {
		return nil, logging.Wrap("initialize download manager", err)
	}

	return &DownloadService{
		client:          client,
		settingManager:  settingManager,
		repo:            repo,
		downloadManager: downloadManager,
	}, nil
}

func (s *DownloadService) GetDownloadList(ctx context.Context, req *request.ListQuery) (response.Page[response.Download], error) {
	validation.NormalizePageSize(req)

	downloads, total, err := s.repo.GetDownloadList(ctx, req)
	if err != nil {
		return response.Page[response.Download]{}, logging.Wrap("get download list", err)
	}

	items := make([]response.Download, len(downloads))
	speedUnit := s.settingManager.GetSetting().General.SpeedDisplayUnit
	for i, record := range downloads {
		items[i] = composeDownload(record)
		items[i].SpeedUnit = speedUnit
	}

	return response.NewPage(items, req.Page, req.Size, total), nil
}

func (s *DownloadService) ProbeMetadata(ctx context.Context, rawURL string) (*response.ProbeMetadataResult, error) {
	parsedURL, err := downloadpkg.ParseURL(rawURL)
	if err != nil {
		return nil, logging.Wrap("parse download URL", err)
	}

	destinationPath := s.settingManager.GetDownloadPath()
	fileName, err := downloadpkg.ResolveFileName(nil, parsedURL, constant.DefaultDownloadFileName, destinationPath)
	if err != nil {
		return nil, logging.Wrap("resolve download file name", err)
	}
	result := &response.ProbeMetadataResult{
		FileName:        fileName,
		Category:        downloadpkg.DetectCategory(fileName),
		DestinationPath: destinationPath,
		TotalBytes:      0,
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodHead, parsedURL.String(), nil)
	if err != nil {
		return result, nil
	}
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, logging.Wrap("probe download URL", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusMethodNotAllowed || resp.StatusCode == http.StatusNotImplemented {
		resp.Body.Close()
		getReq, err := http.NewRequestWithContext(ctx, http.MethodGet, parsedURL.String(), nil)
		if err != nil {
			return nil, logging.Wrap("create GET probe request", err)
		}
		getReq.Header.Set(constant.HeaderRange, "bytes=0-0")
		getReq.Header.Set(constant.HeaderAcceptEncoding, "identity")
		resp, err = s.client.Do(getReq)
		if err != nil {
			return nil, logging.Wrap("GET probe download URL", err)
		}
		defer resp.Body.Close()
	}

	if resp.StatusCode >= 400 {
		return nil, logging.Errorf("probe download URL: server returned HTTP %d", resp.StatusCode)
	}

	fileName, err = downloadpkg.ResolveFileName(resp, parsedURL, constant.DefaultDownloadFileName, destinationPath)
	if err != nil {
		return nil, logging.Wrap("resolve response file name", err)
	}
	result.FileName = fileName
	result.Category = downloadpkg.DetectCategory(fileName)
	result.TotalBytes = resp.ContentLength
	return result, nil
}

func (s *DownloadService) DownloadURL(ctx context.Context, req *request.AddDownload) error {
	if !req.Category.Valid() {
		req.Category = downloadpkg.DetectCategory(req.FileName)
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
	if err := s.repo.InsertHistory(ctx, record); err != nil {
		return logging.Wrap("insert download history", err)
	}

	s.downloadManager.Enqueue(ctx, record)
	return nil
}

func (s *DownloadService) PauseDownload(ctx context.Context, id string) error {
	return s.downloadManager.Pause(ctx, id)
}

func (s *DownloadService) ResumeDownload(ctx context.Context, id string) error {
	return s.downloadManager.Resume(ctx, id)
}

func (s *DownloadService) CanStartDownload(ctx context.Context, id string) (bool, error) {
	return s.downloadManager.CanStart(ctx, id)
}

func (s *DownloadService) CancelDownload(ctx context.Context, id string) error {
	return s.downloadManager.Cancel(ctx, id)
}

func (s *DownloadService) RetryDownload(ctx context.Context, id string) error {
	return s.downloadManager.Retry(ctx, id)
}

func (s *DownloadService) RemoveDownloadHistory(ctx context.Context, id string) error {
	return s.downloadManager.RemoveHistory(ctx, id)
}

func (s *DownloadService) DeleteDownload(ctx context.Context, id string) error {
	return s.downloadManager.DeleteFileAndHistory(ctx, id)
}

func (s *DownloadService) Schedule(ctx context.Context) {
	s.downloadManager.Schedule(ctx)
}

func composeDownload(record *dao.Download) response.Download {
	return response.Download{
		ID:              record.ID,
		URL:             record.URL,
		FileName:        record.FileName,
		Status:          record.Status,
		Category:        record.Category,
		DestinationPath: record.DestinationPath,
		LastError:       record.LastError,
		CreatedAt:       record.CreatedAt.Time,
		CompletedAt:     record.CompletedAt.Ptr(),
		TotalBytes:      record.TotalBytes,
		DownloadedBytes: record.DownloadedBytes,
	}
}
