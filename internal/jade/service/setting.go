package service

import (
	"context"
	"fmt"
	"jade/internal/jade/dao"
	"jade/internal/jade/service/setting"
)

type SettingService struct {
	settingManager *setting.SettingManager
	onUpdated      func(context.Context)
}

func NewSettingService(settingManager *setting.SettingManager, onUpdated ...func(context.Context)) *SettingService {
	var callback func(context.Context)
	if len(onUpdated) > 0 {
		callback = onUpdated[0]
	}
	return &SettingService{
		settingManager: settingManager,
		onUpdated:      callback,
	}
}

func (s *SettingService) GetSettings() dao.AppSetting {
	return s.settingManager.GetSetting()
}

func (s *SettingService) UpdateSettings(ctx context.Context, settings dao.AppSetting) error {
	if settings.Network.MaxConcurrentDownloads < 0 {
		return fmt.Errorf("maximum concurrent downloads must be 0 or greater")
	}
	if settings.Network.MaxConnections < 1 {
		return fmt.Errorf("maximum connections must be 1 or greater")
	}
	if settings.Network.SpeedLimitBit < 0 {
		return fmt.Errorf("speed limit must be 0 or greater")
	}
	if err := s.settingManager.UpdateSettings(ctx, settings); err != nil {
		return err
	}
	if s.onUpdated != nil {
		s.onUpdated(ctx)
	}
	return nil
}
