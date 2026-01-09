package db

import (
	"database/sql"
	"embed"
	"log/slog"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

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

	return runMigrations()
}

func runMigrations() error {
	goose.SetBaseFS(embedMigrations)

	if err := goose.SetDialect("sqlite3"); err != nil {
		return err
	}

	if err := goose.Up(DB, "migrations"); err != nil {
		return err
	}

	return nil
}
