package service

import (
	"jade/internal/jade/repository"
	"jade/internal/jade/service/state"
)

type SettingService struct {
	state *state.State
	repo  repository.SettingRepository
}

func NewSettingService(state *state.State, repo repository.SettingRepository) *SettingService {
	return &SettingService{
		state: state,
		repo:  repo,
	}
}
