package service

import (
	"context"
	"jade/internal/jade/dao"
	"jade/internal/jade/service/setting"
	"jade/internal/logging"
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

func (s *SettingService) SupportsStartup() bool {
	return setting.SupportsStartup()
}

func (s *SettingService) UpdateSettings(ctx context.Context, settings dao.AppSetting) error {
	if !setting.SupportsStartup() {
		settings.General.LaunchOnStartup = false
	}
	if settings.Network.MaxConcurrentDownloads < 0 {
		return logging.Errorf("maximum concurrent downloads must be 0 or greater")
	}
	if settings.Network.MaxConnections < 1 {
		return logging.Errorf("maximum connections must be 1 or greater")
	}
	if settings.Network.SpeedLimitBit < 0 {
		return logging.Errorf("speed limit must be 0 or greater")
	}
	if !settings.Network.SpeedLimitUnit.Valid() {
		return logging.Errorf("invalid speed limit unit")
	}
	if !settings.General.SpeedDisplayUnit.Valid() {
		return logging.Errorf("invalid speed display unit")
	}
	if err := s.settingManager.UpdateSettings(ctx, settings); err != nil {
		return logging.Wrap("update settings", err)
	}
	if err := setting.ConfigureStartup(settings.General.LaunchOnStartup); err != nil {
		return logging.Wrap("configure startup", err)
	}
	if s.onUpdated != nil {
		s.onUpdated(ctx)
	}
	return nil
}
