package service

import (
	"context"
	"jade/internal/jade/repository"
	downloadpkg "jade/internal/jade/service/download"
	"jade/internal/jade/service/setting"
	"jade/internal/logging"
	"path/filepath"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type DialogService struct {
	settingManager setting.Reader

	downloadRepo repository.DownloadRepository
	wails        *application.App
}

func NewDialogService(
	settingManager setting.Reader,
	wails *application.App,
	downloadRepo repository.DownloadRepository,
) *DialogService {
	return &DialogService{
		settingManager: settingManager,
		wails:          wails,
		downloadRepo:   downloadRepo,
	}
}

func (s *DialogService) SelectDirectory() (string, error) {
	path, err := s.wails.Dialog.OpenFile().
		SetTitle("Select Download Folder").
		SetDirectory(s.settingManager.GetDownloadPath()).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()

	if err != nil {
		return "", logging.Wrap("select download directory", err)
	}
	return path, nil
}

func (s *DialogService) OpenDirectory(ctx context.Context, downloadId string) error {
	record, err := s.downloadRepo.GetDownload(ctx, downloadId)
	if err != nil {
		return logging.Wrap("get download for opening directory", err)
	}

	dir, err := downloadpkg.ResolvePath(record.DestinationPath)
	if err != nil {
		return logging.Wrap("resolve download directory", err)
	}

	if err := s.wails.Env.OpenFileManager(dir, false); err != nil {
		return logging.Wrap("open download directory", err)
	}
	return nil
}

func (s *DialogService) OpenFile(ctx context.Context, downloadId string) error {
	record, err := s.downloadRepo.GetDownload(ctx, downloadId)
	if err != nil {
		return logging.Wrap("get download for opening file", err)
	}

	dir, err := downloadpkg.ResolvePath(record.DestinationPath)
	if err != nil {
		return logging.Wrap("resolve downloaded file directory", err)
	}

	path := filepath.Join(dir, record.FileName)
	if err := s.wails.Browser.OpenFile(path); err != nil {
		return logging.Wrap("open downloaded file", err)
	}
	return nil
}
