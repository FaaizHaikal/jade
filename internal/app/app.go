package app

import (
	"context"
	"embed"
	"fmt"
	"jade/internal/config"
	"jade/internal/constant"
	"jade/internal/infra"
	"jade/internal/jade/repository"
	"jade/internal/jade/service"
	"jade/internal/jade/service/event"
	"jade/internal/jade/service/event/producer"
	"jade/internal/jade/service/setting"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

type App struct {
	wails *application.App

	Infra *infra.Infra

	EventManager *event.EventManager
	EventEmitter *event.WailsEmitter

	SettingService      *service.SettingService
	DownloadService     *service.DownloadService
	DialogService       *service.DialogService
	NotificationService *notifications.NotificationService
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

	eventManager := event.NewEventManager()
	eventEmitter := event.NewEmitter(wails)

	activeDownloadProducer := producer.NewActiveDownloadProducer(eventEmitter)

	eventManager.Register(activeDownloadProducer)

	settingManager, err := setting.NewSettingManager(ctx, settingRepo)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize setting manager: %w", err)
	}

	notificationService := notifications.New()
	downloadNotifier := service.NewDownloadNotifier(settingManager, notificationService)
	downloadService, err := service.NewDownloadService(ctx, settingManager, downloadRepo, activeDownloadProducer, downloadNotifier)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize download service: %w", err)
	}
	settingService := service.NewSettingService(settingManager, func(ctx context.Context) {
		downloadService.Schedule(ctx)
		eventEmitter.Emit(constant.EventSettingsUpdated, true)
	})
	dialogService := service.NewDialogService(settingManager, wails, downloadRepo)

	app := &App{
		wails:               wails,
		Infra:               reg,
		EventManager:        eventManager,
		EventEmitter:        eventEmitter,
		SettingService:      settingService,
		DownloadService:     downloadService,
		DialogService:       dialogService,
		NotificationService: notificationService,
	}

	app.RegisterServices()
	app.EventManager.RunBackgrounds(ctx)

	return app, nil
}

func (a *App) RegisterServices() {
	services := []application.Service{
		application.NewService(a.SettingService),
		application.NewService(a.DownloadService),
		application.NewService(a.DialogService),
		application.NewService(a.NotificationService),
	}
	for _, service := range services {
		a.wails.RegisterService(service)
	}
}

func (a *App) Close() {
	a.Infra.Close()
}
