package db

import (
	"database/sql"

	"log/slog"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB(path string) error {
	slog.Info("Initializing database", "path", path)
	var err error
	DB, err = sql.Open("sqlite", path)
	if err != nil {
		return err
	}

	if err := DB.Ping(); err != nil {
		return err
	}

	return createTables()
}

func createTables() error {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS imported_files (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			date TEXT NOT NULL,
			path TEXT NOT NULL,
			processed BOOLEAN DEFAULT 0
		)`,
		`CREATE TABLE IF NOT EXISTS file_rows (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			file_id INTEGER NOT NULL,
			sheet_name TEXT NOT NULL,
			row_index INTEGER NOT NULL,
			data TEXT NOT NULL, -- JSON string of row data
			FOREIGN KEY (file_id) REFERENCES imported_files(id) ON DELETE CASCADE
		)`,
	}

	for _, q := range queries {
		if _, err := DB.Exec(q); err != nil {
			return err
		}
	}

	return nil
}
