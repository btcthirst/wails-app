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

func (m *MockFileRepository) GetFileRaw(ctx context.Context, id int64) (*domain.ImportedFileRaw, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.ImportedFileRaw), args.Error(1)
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
	return nil
}

func (m *MockFileRepository) CreateAccrualRecord(ctx context.Context, record *domain.AccrualRecord) error {
	return nil
}

func (m *MockFileRepository) GetAccrualRecords(ctx context.Context, fileID int64) ([]domain.AccrualRecord, error) {
	return nil, nil
}

func (m *MockFileRepository) GetRowsRawWithLimit(ctx context.Context, sheetID int64, limit int) ([]domain.SheetRowRaw, error) {
	return nil, nil
}

type MockOwnerRepository struct{}

func (m *MockOwnerRepository) CreateOwner(ctx context.Context, owner *domain.Owner) (int64, error) {
	return 1, nil
}

func (m *MockOwnerRepository) UpdateOwner(ctx context.Context, owner *domain.Owner) error {
	return nil
}

func (m *MockOwnerRepository) GetOwnerByFullName(ctx context.Context, fullName string) (*domain.Owner, error) {
	return nil, nil
}

func (m *MockOwnerRepository) GetOwners(ctx context.Context) ([]domain.Owner, error) {
	return nil, nil
}

func (m *MockOwnerRepository) AddOwnerAccount(ctx context.Context, ownerID int64, account string) error {
	return nil
}

func (m *MockOwnerRepository) GetOwnerAccounts(ctx context.Context, ownerID int64) ([]string, error) {
	return nil, nil
}

func (m *MockOwnerRepository) DeleteOwnerAccounts(ctx context.Context, ownerID int64) error {
	return nil
}

func (m *MockOwnerRepository) DeleteOwner(ctx context.Context, id int64) error {
	return nil
}

type MockAccrualRepository struct{}

func (m *MockAccrualRepository) CreateAccrualRecord(ctx context.Context, record *domain.AccrualRecord) error {
	return nil
}

func (m *MockAccrualRepository) GetAccrualRecords(ctx context.Context, fileID int64) ([]domain.AccrualRecord, error) {
	return nil, nil
}

type MockStatementRepository struct{}

func (m *MockStatementRepository) CreateStatementRecord(ctx context.Context, record *domain.StatementRecord) error {
	return nil
}

func (m *MockStatementRepository) GetStatementRecords(ctx context.Context, fileID int64) ([]domain.StatementRecord, error) {
	return nil, nil
}
