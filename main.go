package main

import (
	"embed"
	"log"
	"runtime/debug"

	jadeApp "jade/internal/app"
	"jade/internal/logging"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed all:internal/migration/*.sql
var migrations embed.FS

func main() {
	logFile, err := logging.Setup()
	if err != nil {
		log.Printf("failed to set up local logging: %v", err)
	} else {
		defer logFile.Close()
	}

	defer func() {
		if recovered := recover(); recovered != nil {
			log.Printf("panic: %v\n%s", recovered, debug.Stack())
		}
	}()

	var window application.Window

	app := newApplication(func() {
		showWindow(window)
	})

	window = newMainWindow(app)

	setupWindowLifecycle(window)
	setupApplicationEvents(app, window)
	setupSystemTray(app, window)

	core, err := jadeApp.NewApp(app.Context(), migrations, app)
	if err != nil {
		log.Printf("failed to initialize application core: %v", err)
		return
	}
	defer core.Close()

	if err := app.Run(); err != nil {
		log.Printf("application stopped with error: %v", err)
	}
}

func newApplication(onSecondInstance func()) *application.App {
	return application.New(application.Options{
		Name:        "Jade",
		Description: "Just Another Download Engine",

		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},

		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.faaizhaikal.jade",
			OnSecondInstanceLaunch: func(_ application.SecondInstanceData) {
				onSecondInstance()
			},
		},

		Windows: application.WindowsOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		Linux: application.LinuxOptions{
			DisableQuitOnLastWindowClosed: true,
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: false,
		},
	})
}

func newMainWindow(app *application.App) application.Window {
	return app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "Jade",
		Width:  1000,
		Height: 618,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		URL: "/",
	})
}

func setupWindowLifecycle(window application.Window) {
	window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		event.Cancel()

		application.InvokeAsync(func() {
			window.Hide()
		})
	})
}

func setupApplicationEvents(app *application.App, window application.Window) {
	app.Event.OnApplicationEvent(events.Mac.ApplicationShouldHandleReopen, func(_ *application.ApplicationEvent) {
		showWindow(window)
	})
}

func setupSystemTray(app *application.App, window application.Window) {
	menu := app.NewMenu()
	menu.Add("Show Window").OnClick(func(_ *application.Context) {
		showWindow(window)
	})
	menu.Add("Quit").OnClick(func(_ *application.Context) {
		app.Quit()
	})

	tray := app.SystemTray.New()
	tray.SetMenu(menu)
	tray.AttachWindow(window)

	tray.OnClick(func() {
		showWindow(window)
	})

	tray.OnRightClick(func() {
		tray.ShowMenu()
	})
}

func showWindow(window application.Window) {
	if window == nil {
		return
	}

	application.InvokeAsync(func() {
		window.Show()
		window.Restore()
		window.Focus()
	})
}
