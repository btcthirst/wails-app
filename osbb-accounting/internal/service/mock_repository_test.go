package service

import (
	"context"

	"github.com/btcthirst/osbb-accounting/internal/domain"
	"github.com/stretchr/testify/mock"
)

type MockFileRepository struct {
	mock.Mock
}

func (m *MockFileRepository) CreateFileRaw(ctx context.Context, file *domain.ImportedFileRaw) error {
	args := m.Called(ctx, file)
	if f, ok := args.Get(0).(*domain.ImportedFileRaw); ok {
		*file = *f
	}
	return args.Error(1)
}

func (m *MockFileRepository) GetFilesRaw(ctx context.Context) ([]domain.ImportedFileRaw, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.ImportedFileRaw), args.Error(1)
}

func (m *MockFileRepository) CreateSheetRaw(ctx context.Context, sheet *domain.FileSheetRaw) error {
	args := m.Called(ctx, sheet)
	if s, ok := args.Get(0).(*domain.FileSheetRaw); ok {
		*sheet = *s
	}
	return args.Error(1)
}

func (m *MockFileRepository) GetSheetsRaw(ctx context.Context, fileID int64) ([]domain.FileSheetRaw, error) {
	args := m.Called(ctx, fileID)
	return args.Get(0).([]domain.FileSheetRaw), args.Error(1)
}

func (m *MockFileRepository) CreateRowRaw(ctx context.Context, row *domain.SheetRowRaw) error {
	args := m.Called(ctx, row)
	if r, ok := args.Get(0).(*domain.SheetRowRaw); ok {
		*row = *r
	}
	return args.Error(1)
}

func (m *MockFileRepository) GetRowsRaw(ctx context.Context, sheetID int64) ([]domain.SheetRowRaw, error) {
	args := m.Called(ctx, sheetID)
	return args.Get(0).([]domain.SheetRowRaw), args.Error(1)
}

func (m *MockFileRepository) DeleteFileRaw(ctx context.Context, id int64) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockFileRepository) UpdateRowRaw(ctx context.Context, rowID int64, rawCells string) error {
	args := m.Called(ctx, rowID, rawCells)
	return args.Error(0)
}
