package service

import (
	"context"
	"jade/internal/jade/dao"
	"jade/internal/jade/service/setting"
)

type SettingService struct {
	settingManager *setting.SettingManager
}

func NewSettingService(settingManager *setting.SettingManager) *SettingService {
	return &SettingService{
		settingManager: settingManager,
	}
}

func (s *SettingService) GetSettings() dao.AppSetting {
	return s.settingManager.GetSetting()
}

func (s *SettingService) UpdateSettings(ctx context.Context, settings dao.AppSetting) error {
	return s.settingManager.UpdateSettings(ctx, settings)
}
