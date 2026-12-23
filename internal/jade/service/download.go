package service

import (
	"context"
	"fmt"
	"jade/internal/jade/entity"
	"jade/internal/jade/repository"
	"jade/internal/jade/request"
	"jade/internal/jade/response"
	"jade/internal/jade/service/download"
	"jade/internal/jade/service/state"
	"jade/internal/jade/validation"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	DefaultTimeout          = time.Second * 30
	DefaultDownloadFileName = "download"
)

type DownloadService struct {
	client      *http.Client
	downloadDir string

	state *state.State
	repo  repository.DownloadRepository
}

func NewDownloadService(state *state.State, repo repository.DownloadRepository) (*DownloadService, error) {
	downloadPath, err := resolveDownloadPath(state.GetSetting().General.DownloadPath)
	if err != nil {
		return nil, fmt.Errorf("resolve download path: %w", err)
	}

	if err := os.MkdirAll(downloadPath, 0755); err != nil {
		return nil, fmt.Errorf("create download dir: %w", err)
	}

	return &DownloadService{
		client: &http.Client{
			Transport: &http.Transport{
				MaxIdleConns:        100,
				MaxIdleConnsPerHost: 16,
				MaxConnsPerHost:     16,
				IdleConnTimeout:     DefaultTimeout,
			},
		},
		downloadDir: downloadPath,
		state:       state,
		repo:        repo,
	}, nil
}

func resolveDownloadPath(path string) (string, error) {
	if path == "~" || strings.HasPrefix(path, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}

		return filepath.Join(home, strings.TrimPrefix(path, "~/")), nil
	}

	return path, nil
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

func (s *DownloadService) DownloadURL(ctx context.Context, req *request.AddDownload) error {
	return nil
}

func composeDownload(d *entity.Download) response.Download {
	return response.Download{
		ID:              d.ID,
		URL:             d.URL,
		FileName:        d.FileName,
		Status:          d.Status,
		Category:        d.Category,
		DestinationPath: d.DestinationPath,
		TempPath:        d.TempPath,
		ETag:            d.ETag,
		LastError:       d.LastError,
		CreatedAt:       d.CreatedAt,
		CompletedAt:     d.CompletedAt,
		TotalBytes:      d.TotalBytes,
		DownloadedBytes: d.DownloadedBytes,
	}
}
