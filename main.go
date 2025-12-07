package main

import (
	"embed"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	"github.com/wailsapp/wails/v2/pkg/options/linux"

	"wails-app/internal/app"
	"wails-app/internal/infrastructure/logger"
	"wails-app/internal/infrastructure/persistence"
)

//go:embed all:frontend/dist/frontend/browser
var assets embed.FS

//go:embed migrations/*.sql
var migrationsFS embed.FS

func main() {
	// Initialize Logger
	log := logger.NewLogger()

	// Initialize Database
	db, err := persistence.NewSQLiteConnection("osbb.db", log)
	if err != nil {
		log.Error("Failed to connect to database", "error", err)
		panic(err)
	}
	defer db.Close()

	// Run Migrations
	if err := persistence.RunMigrations(db, migrationsFS, log); err != nil {
		log.Error("Failed to run migrations", "error", err)
		panic(err)
	}

	// Create an instance of the app structure
	application := app.NewApp()

	// Create application with options
	err = wails.Run(&options.App{
		Title:  "wails-app",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 255},
		OnStartup:        application.Startup,
		Linux: &linux.Options{
			WebviewGpuPolicy: linux.WebviewGpuPolicyNever,
		},
		Bind: []interface{}{
			application,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
