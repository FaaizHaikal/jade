package state

import (
	"jade/internal/jade/entity"
	"sync"
)

// holds the app state
type State struct {
	mu       sync.RWMutex
	settings *entity.AppSetting
}

func NewAppState(settings *entity.AppSetting) *State {
	return &State{
		settings: settings,
	}
}

func (s *State) UpdateSetting(settings *entity.AppSetting) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.settings = settings
}

func (s *State) GetSetting() *entity.AppSetting {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.settings
}

func (s *State) GetDownloadPath() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.settings.General.DownloadPath
}
