package state

import (
	"jade/internal/jade/dao"
	"sync"
)

// holds the app state
type State struct {
	mu       sync.RWMutex
	settings *dao.AppSetting
}

func NewAppState(settings *dao.AppSetting) *State {
	return &State{
		settings: settings,
	}
}

func (s *State) UpdateSetting(settings *dao.AppSetting) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.settings = settings
}

func (s *State) GetSetting() *dao.AppSetting {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.settings
}

func (s *State) GetDownloadPath() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.settings.General.DownloadPath
}
