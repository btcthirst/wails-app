package persistence

import (
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	_ "github.com/mattn/go-sqlite3" // Import SQLite driver
)

// NewSQLiteConnection establishes a connection to the SQLite database.
// It ensures the database file exists and enables foreign keys.
func NewSQLiteConnection(dbName string, logger *slog.Logger) (*sql.DB, error) {
	// Ensure the directory exists
	dir := filepath.Dir(dbName)
	if dir != "." {
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("failed to create database directory: %w", err)
		}
	}

	// Connect to the database
	db, err := sql.Open("sqlite3", dbName)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Verify connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	// Enable Foreign Keys
	if _, err := db.Exec("PRAGMA foreign_keys = ON;"); err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to enable foreign keys: %w", err)
	}

	// Set connection pool settings for desktop app usage
	db.SetMaxOpenConns(1) // SQLite supports only one writer, so 1 is safe to avoid locking issues
	db.SetMaxIdleConns(1)

	logger.Info("Connected to SQLite database", "path", dbName)

	return db, nil
}
