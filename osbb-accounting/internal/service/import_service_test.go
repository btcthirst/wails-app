package service

import (
	"context"
	"os"
	"testing"

	"github.com/btcthirst/osbb-accounting/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/xuri/excelize/v2"
)

func TestImportService_ProcessFile(t *testing.T) {
	mockRepo := &MockFileRepository{}
	mockStatementRepo := &MockStatementRepository{}
	mockAccrualRepo := &MockAccrualRepository{}
	mockOwnerRepo := &MockOwnerRepository{}
	svc := NewImportService(nil, mockRepo, mockStatementRepo, mockAccrualRepo, mockOwnerRepo)
	ctx := context.Background()

	// Create a temporary XLSX file
	f := excelize.NewFile()
	sheetName := "Sheet1"
	f.NewSheet(sheetName)
	f.SetCellValue(sheetName, "A1", "Test Data")
	tmpFile := "test_process.xlsx"
	require.NoError(t, f.SaveAs(tmpFile))
	defer os.Remove(tmpFile)

	fileID := int64(1)
	targetFile := domain.ImportedFileRaw{
		ID:     fileID,
		Source: tmpFile,
	}

	// Mock GetFilesRaw to return our target file
	mockRepo.On("GetFilesRaw", ctx).Return([]domain.ImportedFileRaw{targetFile}, nil)

	// Mock CreateSheetRaw
	mockRepo.On("CreateSheetRaw", ctx, mock.AnythingOfType("*domain.FileSheetRaw")).Return(&domain.FileSheetRaw{ID: 10}, nil)

	// Mock CreateRowRaw
	mockRepo.On("CreateRowRaw", ctx, mock.AnythingOfType("*domain.SheetRowRaw")).Return(&domain.SheetRowRaw{ID: 100}, nil)

	err := svc.ProcessFile(ctx, fileID)
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}
