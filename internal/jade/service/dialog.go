package service

import (
	"fmt"
	"jade/internal/jade/service/state"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type DialogService struct {
	state *state.State
	wails *application.App
}

func NewDialogService(state *state.State) *DialogService {
	return &DialogService{
		state: state,
	}
}

//wails:ignore
func (s *DialogService) InjectApp(w *application.App) {
	s.wails = w
}

func (s *DialogService) SelectDirectory() (string, error) {
	path, err := s.wails.Dialog.OpenFile().
		SetTitle("Select Download Folder").
		SetDirectory(s.state.GetDownloadPath()).
		CanChooseDirectories(true).
		CanChooseFiles(false).
		PromptForSingleSelection()

	if err != nil {
		return "", fmt.Errorf("failed to select directory: %w", err)
	}
	return path, nil
}
