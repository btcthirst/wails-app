package repository

import (
	"context"
	"database/sql"
	"testing"

	"github.com/btcthirst/osbb-accounting/internal/domain"
	"github.com/btcthirst/osbb-accounting/internal/storage"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) *sql.DB {
	db, err := storage.NewSQLiteStorage(":memory:")
	require.NoError(t, err)
	return db
}

func TestSQLiteFileRepository_CreateFileRaw(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewSQLiteFileRepository(db)
	ctx := context.Background()

	file := &domain.ImportedFileRaw{
		Filename: "test.xlsx",
		Checksum: "abc123",
		Source:   "local",
	}

	err := repo.CreateFileRaw(ctx, file)
	assert.NoError(t, err)
	assert.NotZero(t, file.ID)

	files, err := repo.GetFilesRaw(ctx)
	assert.NoError(t, err)
	assert.Len(t, files, 1)
	assert.Equal(t, file.Filename, files[0].Filename)
}

func TestSQLiteFileRepository_CreateSheetRaw(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewSQLiteFileRepository(db)
	ctx := context.Background()

	file := &domain.ImportedFileRaw{Filename: "test.xlsx", Checksum: "abc", Source: "local"}
	require.NoError(t, repo.CreateFileRaw(ctx, file))

	sheet := &domain.FileSheetRaw{
		FileID:     file.ID,
		SheetName:  "Sheet1",
		SheetIndex: 0,
	}

	err := repo.CreateSheetRaw(ctx, sheet)
	assert.NoError(t, err)
	assert.NotZero(t, sheet.ID)

	sheets, err := repo.GetSheetsRaw(ctx, file.ID)
	assert.NoError(t, err)
	assert.Len(t, sheets, 1)
	assert.Equal(t, sheet.SheetName, sheets[0].SheetName)
}

func TestSQLiteFileRepository_CreateRowRaw(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := NewSQLiteFileRepository(db)
	ctx := context.Background()

	file := &domain.ImportedFileRaw{Filename: "test.xlsx", Checksum: "abc", Source: "local"}
	require.NoError(t, repo.CreateFileRaw(ctx, file))

	sheet := &domain.FileSheetRaw{FileID: file.ID, SheetName: "Sheet1", SheetIndex: 0}
	require.NoError(t, repo.CreateSheetRaw(ctx, sheet))

	row := &domain.SheetRowRaw{
		SheetID:  sheet.ID,
		RowIndex: 0,
		RawCells: `{"0": "data"}`,
		Checksum: "row-abc",
	}

	err := repo.CreateRowRaw(ctx, row)
	assert.NoError(t, err)
	assert.NotZero(t, row.ID)

	rows, err := repo.GetRowsRaw(ctx, sheet.ID)
	assert.NoError(t, err)
	assert.Len(t, rows, 1)
	assert.Equal(t, row.RawCells, rows[0].RawCells)
}
