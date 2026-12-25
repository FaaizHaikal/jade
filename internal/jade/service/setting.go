package service

import (
	"jade/internal/jade/repository"
	"jade/internal/jade/service/setting"
)

type SettingService struct {
	settingManager *setting.SettingManager
	repo           repository.SettingRepository
}

func NewSettingService(settingManager *setting.SettingManager, repo repository.SettingRepository) *SettingService {
	return &SettingService{
		settingManager: settingManager,
		repo:           repo,
	}
}
