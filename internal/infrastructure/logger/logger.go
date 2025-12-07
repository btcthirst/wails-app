package logger

import (
	"log/slog"
	"os"
)

// NewLogger creates a new structured logger instance.
// In a real application, you might want to configure this based on environment (dev/prod).
func NewLogger() *slog.Logger {
	// Use JSON handler for structured logging, or TextHandler for human-readable output in dev.
	// For this desktop app, TextHandler is probably nicer for the console.
	opts := &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}
	handler := slog.NewTextHandler(os.Stdout, opts)
	logger := slog.New(handler)

	// Set as default logger
	slog.SetDefault(logger)

	return logger
}
