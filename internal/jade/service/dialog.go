package service

import (
	"fmt"
	"jade/internal/jade/service/setting"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type DialogService struct {
	settingManager *setting.SettingManager
	wails          *application.App
}

func NewDialogService(settingManager *setting.SettingManager, wails *application.App) *DialogService {
	return &DialogService{
		settingManager: settingManager,
		wails:          wails,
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
