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

	"github.com/wailsapp/wails/v3/pkg/application"
)

type App struct {
	Infra           *infra.Infra
	SettingService  *service.SettingService
	DownloadService *service.DownloadService
	DialogService   *service.DialogService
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
	dialogService := service.NewDialogService(state)

	return &App{
		Infra:           reg,
		SettingService:  settingService,
		DownloadService: downloadService,
		DialogService:   dialogService,
	}, nil
}

func (a *App) InjectWails(w *application.App) {
	a.DialogService.InjectApp(w)
}

func (a *App) Close() {
	a.Infra.Close()
}
