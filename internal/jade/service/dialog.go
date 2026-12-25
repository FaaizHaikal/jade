package service

import (
	"context"
	"fmt"
	"jade/internal/jade/repository"
	downloadpkg "jade/internal/jade/service/download"
	"jade/internal/jade/service/setting"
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
		return "", fmt.Errorf("failed to select directory: %w", err)
	}
	return path, nil
}

func (s *DialogService) OpenDirectory(ctx context.Context, downloadId string) error {
	record, err := s.downloadRepo.GetDownload(ctx, downloadId)
	if err != nil {
		return err
	}

	dir, err := downloadpkg.ResolvePath(record.DestinationPath)
	if err != nil {
		return err
	}

	path := filepath.Join(dir, record.FileName)
	return s.wails.Env.OpenFileManager(path, false)
}

func (s *DialogService) OpenFile(ctx context.Context, downloadId string) error {
	record, err := s.downloadRepo.GetDownload(ctx, downloadId)
	if err != nil {
		return err
	}

	dir, err := downloadpkg.ResolvePath(record.DestinationPath)
	if err != nil {
		return err
	}

	path := filepath.Join(dir, record.FileName)
	return s.wails.Browser.OpenFile(path)
}

func (s *DialogService) OpenSettingsWindow() error {
	const name = "jade-settings"
	if window, exists := s.wails.Window.GetByName(name); exists {
		window.Show()
		return nil
	}

	s.wails.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:      name,
		Title:     "J.A.D.E Settings",
		Width:     720,
		Height:    520,
		MinWidth:  600,
		MinHeight: 420,
		URL:       "/?view=settings",
	})
	return nil
}
