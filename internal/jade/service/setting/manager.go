package setting

import (
	"context"
	"fmt"
	"jade/internal/jade/dao"
	"jade/internal/jade/repository"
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
		return nil, fmt.Errorf("failed to seed default settings: %w", err)
	}

	settings, err := repo.GetSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get settings: %w", err)
	}

	return &SettingManager{
		settings: *settings,
		repo:     repo,
	}, nil
}

func (s *SettingManager) UpdateSettings(ctx context.Context, settings dao.AppSetting) error {
	if err := s.repo.UpdateSettings(ctx, &settings); err != nil {
		return err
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
