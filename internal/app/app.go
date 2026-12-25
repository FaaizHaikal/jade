package app

import (
	"context"
	"embed"
	"fmt"
	"jade/internal/config"
	"jade/internal/infra"
	"jade/internal/jade/repository"
	"jade/internal/jade/service"
	"jade/internal/jade/service/event"
	"jade/internal/jade/service/event/producer"
	"jade/internal/jade/service/setting"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type App struct {
	wails *application.App

	Infra *infra.Infra

	EventManager *event.EventManager
	EventEmitter *event.WailsEmitter

	SettingService  *service.SettingService
	DownloadService *service.DownloadService
	DialogService   *service.DialogService
}

func NewApp(ctx context.Context, migrations embed.FS, wails *application.App) (*App, error) {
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
	savedSetting, err := settingRepo.GetSettings(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to get app settings: %w", err)
	}

	eventManager := event.NewEventManager()
	eventEmitter := event.NewEmitter(wails)

	activeDownloadProducer := producer.NewActiveDownloadProducer(eventEmitter)

	eventManager.Register(activeDownloadProducer)

	settingManager := setting.NewSettingManager(*savedSetting)

	settingService := service.NewSettingService(settingManager, settingRepo)
	downloadService, err := service.NewDownloadService(settingManager, downloadRepo, activeDownloadProducer)
	dialogService := service.NewDialogService(settingManager, wails)

	app := &App{
		wails:           wails,
		Infra:           reg,
		EventManager:    eventManager,
		EventEmitter:    eventEmitter,
		SettingService:  settingService,
		DownloadService: downloadService,
		DialogService:   dialogService,
	}

	app.RegisterServices()
	app.EventManager.RunBackgrounds(ctx)

	return app, nil
}

func (a *App) RegisterServices() {
	a.wails.RegisterService(application.NewService(a.SettingService))
	a.wails.RegisterService(application.NewService(a.DownloadService))
	a.wails.RegisterService(application.NewService(a.DialogService))
}

func (a *App) Close() {
	a.Infra.Close()
}
