package repository

import (
	"context"

	"github.com/btcthirst/osbb-accounting/internal/domain"
)

type FileRepository interface {
	CreateFileRaw(ctx context.Context, file *domain.ImportedFileRaw) error
	GetFilesRaw(ctx context.Context) ([]domain.ImportedFileRaw, error)
	GetFileRaw(ctx context.Context, id int64) (*domain.ImportedFileRaw, error)
	CreateSheetRaw(ctx context.Context, sheet *domain.FileSheetRaw) error
	GetSheetsRaw(ctx context.Context, fileID int64) ([]domain.FileSheetRaw, error)
	CreateRowRaw(ctx context.Context, row *domain.SheetRowRaw) error
	GetRowsRaw(ctx context.Context, sheetID int64) ([]domain.SheetRowRaw, error)
	GetRowsRawWithLimit(ctx context.Context, sheetID int64, limit int) ([]domain.SheetRowRaw, error)
	DeleteFileRaw(ctx context.Context, id int64) error
	UpdateRowRaw(ctx context.Context, rowID int64, rawCells string) error
}
