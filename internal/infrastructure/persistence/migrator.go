package persistence

import (
	"database/sql"
	"fmt"
	"io/fs"
	"log/slog"
	"sort"
	"strings"
)

// RunMigrations executes SQL migration files from the provided file system.
func RunMigrations(db *sql.DB, migrationsFS fs.FS, logger *slog.Logger) error {
	// Create migrations table if not exists
	_, err := db.Exec(`CREATE TABLE IF NOT EXISTS schema_migrations (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL UNIQUE,
		applied_at INTEGER NOT NULL DEFAULT (strftime('%s', 'now'))
	);`)
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	// Read migration files
	files, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return fmt.Errorf("failed to read migrations directory: %w", err)
	}

	// Filter and sort files
	var migrationFiles []string
	for _, file := range files {
		if !file.IsDir() && strings.HasSuffix(file.Name(), ".sql") {
			migrationFiles = append(migrationFiles, file.Name())
		}
	}
	sort.Strings(migrationFiles)

	// Apply migrations
	for _, filename := range migrationFiles {
		if err := applyMigration(db, migrationsFS, filename, logger); err != nil {
			return err
		}
	}

	return nil
}

func applyMigration(db *sql.DB, migrationsFS fs.FS, filename string, logger *slog.Logger) error {
	// Check if migration is already applied
	var exists int
	err := db.QueryRow("SELECT COUNT(1) FROM schema_migrations WHERE name = ?", filename).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check migration status: %w", err)
	}

	if exists > 0 {
		// Already applied
		return nil
	}

	logger.Info("Applying migration", "file", filename)

	// Read SQL content
	content, err := fs.ReadFile(migrationsFS, "migrations/"+filename)
	if err != nil {
		return fmt.Errorf("failed to read migration file %s: %w", filename, err)
	}

	// Execute migration in a transaction
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(string(content)); err != nil {
		return fmt.Errorf("failed to execute migration %s: %w", filename, err)
	}

	// Record migration
	if _, err := tx.Exec("INSERT INTO schema_migrations (name) VALUES (?)", filename); err != nil {
		return fmt.Errorf("failed to record migration %s: %w", filename, err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	logger.Info("Migration applied successfully", "file", filename)
	return nil
}
