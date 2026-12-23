package app

import (
	"context"
	"embed"
	"fmt"
	"jade/internal/config"
	"jade/internal/infra"
	"jade/internal/jade/repository"
	"jade/internal/jade/service"
	"jade/internal/jade/service/state"
)

type App struct {
	Infra           *infra.Infra
	SettingService  *service.SettingService
	DownloadService *service.DownloadService
}

func NewApp(ctx context.Context, migrations embed.FS) (*App, error) {
	cfg := config.NewDefault()

	reg, err := infra.Registry(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("failed to registry infra: %w", err)
	}

	sqlite := reg.Get(infra.SQLiteKey).(*infra.SQLite)
	err = sqlite.Migrate(migrations)
	if err != nil {
		return nil, fmt.Errorf("failed to migrate: %w", err)
	}

	settingRepo := repository.NewSettingRepository(sqlite.DB())
	downloadRepo := repository.NewDownloadRepository(sqlite.DB())

	// seed default settings
	err = settingRepo.SeedDefault(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to seed default setting: %w", err)
	}

	// load saved settings
	setting, err := settingRepo.GetSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get app settings: %w", err)
	}

	state := state.NewAppState(setting)

	settingService := service.NewSettingService(state, settingRepo)
	downloadService, err := service.NewDownloadService(state, downloadRepo)

	return &App{
		Infra:           reg,
		SettingService:  settingService,
		DownloadService: downloadService,
	}, nil
}

func (a *App) Close() {
	a.Infra.Close()
}
