package setting

import (
	"context"
	"jade/internal/constant"
	"jade/internal/jade/dao"
	"jade/internal/jade/repository"
	"jade/internal/logging"
	"os"
	"path/filepath"
	"sync"
)

type SettingManager struct {
	mu       sync.RWMutex
	settings dao.AppSetting
	repo     repository.SettingRepository
}

type Reader interface {
	GetDownloadPath() string
	GetSetting() dao.AppSetting
}

func NewSettingManager(ctx context.Context, repo repository.SettingRepository) (*SettingManager, error) {
	if err := repo.SeedDefault(ctx); err != nil {
		return nil, logging.Wrap("seed default settings", err)
	}

	settings, err := repo.GetSettings(ctx)
	if err != nil {
		return nil, logging.Wrap("get settings", err)
	}

	changed := normalizeSettings(settings)
	if changed {
		if err := repo.UpdateSettings(ctx, settings); err != nil {
			return nil, logging.Wrap("normalize settings", err)
		}
	}

	if settings.General.LaunchOnStartup {
		if err := ConfigureStartup(true); err != nil {
			return nil, logging.Wrap("configure startup", err)
		}
	}

	return &SettingManager{
		settings: *settings,
		repo:     repo,
	}, nil
}

func normalizeSettings(settings *dao.AppSetting) bool {
	changed := false
	if !SupportsStartup() && settings.General.LaunchOnStartup {
		settings.General.LaunchOnStartup = false
		changed = true
	}
	path := settings.General.DownloadPath
	if path == "~" || path == "~/Downloads" || path == "~\\Downloads" {
		home, err := os.UserHomeDir()
		if err == nil {
			settings.General.DownloadPath = filepath.Join(home, "Downloads")
			changed = true
		}
	}
	if !settings.Network.SpeedLimitUnit.Valid() {
		settings.Network.SpeedLimitUnit = constant.SpeedUnitMegabytesPerSecond
		changed = true
	}
	if !settings.General.SpeedDisplayUnit.Valid() {
		settings.General.SpeedDisplayUnit = constant.SpeedUnitMegabytesPerSecond
		changed = true
	}
	return changed
}

func (s *SettingManager) UpdateSettings(ctx context.Context, settings dao.AppSetting) error {
	if err := s.repo.UpdateSettings(ctx, &settings); err != nil {
		return logging.Wrap("update settings", err)
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	s.settings = settings
	return nil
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
