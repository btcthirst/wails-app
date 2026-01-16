package main

import (
	"embed"
	_ "embed"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/btcthirst/osbb-accounting/internal/config"
	"github.com/btcthirst/osbb-accounting/internal/repository/sqlite"
	"github.com/btcthirst/osbb-accounting/internal/service"
	"github.com/btcthirst/osbb-accounting/internal/storage"
	"github.com/btcthirst/osbb-accounting/pkg/logger"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Wails uses Go's `embed` package to embed the frontend files into the binary.
// Any files in the frontend/dist folder will be embedded into the binary and
// made available to the frontend.
// See https://pkg.go.dev/embed for more information.

//go:embed all:frontend/dist
var assets embed.FS

func init() {
	// Register a custom event whose associated data type is string.
	// This is not required, but the binding generator will pick up registered events
	// and provide a strongly typed JS/TS API for them.
	application.RegisterEvent[string]("time")
}

// main function serves as the application's entry point. It initializes the application, creates a window,
// and starts a goroutine that emits a time-based event every second. It subsequently runs the application and
// logs any error that might occur.
func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		fmt.Printf("Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Initialize logger with config
	logLevel := slog.LevelInfo
	switch strings.ToLower(cfg.Logging.Level) {
	case "debug":
		logLevel = slog.LevelDebug
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	}
	logger.Init(logLevel)
	slog.Info("Starting application")

	dbInstance, err := storage.NewSQLiteStorage(cfg.Database)
	if err != nil {
		slog.Error("Failed to initialize database", "error", err)
		os.Exit(1)
	}

	fileRepo := sqlite.NewSQLiteFileRepository(dbInstance)
	statementRepo := sqlite.NewSQLiteStatementRepository(dbInstance)
	accrualRepo := sqlite.NewSQLiteAccrualRepository(dbInstance)
	ownerRepo := sqlite.NewSQLiteOwnerRepository(dbInstance)
	importService := service.NewImportService(nil, fileRepo, statementRepo, accrualRepo, ownerRepo)
	ownerService := service.NewOwnerService(ownerRepo)

	// Create a new Wails application by providing the necessary options.
	app := application.New(application.Options{
		Name:        "osbb-accounting",
		Description: "A demo of using raw HTML & CSS",
		Services: []application.Service{
			application.NewService(importService),
			application.NewService(ownerService),
		},
		Assets: application.AssetOptions{
			Handler: application.AssetFileServerFS(assets),
		},
		Mac: application.MacOptions{
			ApplicationShouldTerminateAfterLastWindowClosed: true,
		},
	})

	importService.SetApp(app)

	// Create a new window with the necessary options.
	// 'Title' is the title of the window.
	// 'Mac' options tailor the window when running on macOS.
	// 'BackgroundColour' is the background colour of the window.
	// 'URL' is the URL that will be loaded into the webview.
	app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:  cfg.Server.WindowTitle,
		Width:  cfg.Server.Width,
		Height: cfg.Server.Height,
		Mac: application.MacWindow{
			InvisibleTitleBarHeight: 50,
			Backdrop:                application.MacBackdropTranslucent,
			TitleBar:                application.MacTitleBarHiddenInset,
		},
		BackgroundColour: application.NewRGB(27, 38, 54),
		URL:              "/",
	})

	// Create a goroutine that emits an event containing the current time every second.
	// The frontend can listen to this event and update the UI accordingly.
	go func() {
		for {
			now := time.Now().Format(time.RFC1123)
			app.Event.Emit("time", now)
			time.Sleep(time.Second)
		}
	}()

	// Run the application. This blocks until the application has been exited.
	err = app.Run()

	// If an error occurred while running the application, log it and exit.
	if err != nil {
		slog.Error("Application error", "error", err)
		os.Exit(1)
	}
}
