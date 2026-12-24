package main

import (
	"context"
	"embed"

	"log"

	jadeApp "jade/internal/app"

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

func main() {
	app := application.New(application.Options{
		Name:        "J.A.D.E",
		Description: "Just Another Download Engine",
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	// main window
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  "J.A.D.E",
		Width:  1000,
		Height: 618,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		URL: "/",
	})

	ctx := context.Background()
	core, err := jadeApp.NewApp(ctx, migrations, app)
	if err != nil {
		log.Fatal(err)
		return
	}
	defer core.Close()

	// Run the application. This blocks until the application has been exited.
	err = app.Run()
	if err != nil {
		log.Fatal(err)
	}
}
