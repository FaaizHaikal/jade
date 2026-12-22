package main

import (
	"context"
	"embed"
	"jade/internal/app"

	"log"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

//go:embed all:internal/migration/*.sql
var migrations embed.FS

func init() {
	application.RegisterEvent[string]("time")
}

func main() {
	ctx := context.Background()

	core, err := app.NewApp(ctx, migrations)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer core.Close()

	app := application.New(application.Options{
		Name:        "jade",
		Description: "A demo of using raw HTML & CSS",
		Services: []application.Service{
			application.NewService(core.SettingService),
			application.NewService(core.DownloadService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Window 1",
		// Window sized to the golden ratio (1000 / 618 ≈ 1.618).
		Width:  1000,
		Height: 618,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(6, 7, 15),
		URL:              "/",
	})

	go func() {
		for {
			now := time.Now().Format(time.RFC1123)
			app.Event.Emit("time", now)
			time.Sleep(time.Second)
		}
	}()

	// Run the application. This blocks until the application has been exited.
	err = app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
