package setting

import (
	"jade/internal/jade/dao"
	"sync"
)

type SettingManager struct {
	mu       sync.RWMutex
	settings dao.AppSetting
}

func NewSettingManager(settings dao.AppSetting) *SettingManager {
	return &SettingManager{
		settings: settings,
	}
}

func (s *SettingManager) UpdateSetting(settings dao.AppSetting) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.settings = settings
}

func (s *SettingManager) GetDownloadPath() string {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.settings.General.DownloadPath
}

func (s *SettingManager) GetSetting() dao.AppSetting {
	s.mu.RLock()
	defer s.mu.RUnlock()

	return s.settings
}
