package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"github.com/btcthirst/osbb-accounting/internal/domain"
	"github.com/btcthirst/osbb-accounting/internal/repository"
	"github.com/btcthirst/osbb-accounting/internal/validation"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/xuri/excelize/v2"
)

type ImportedFile struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Date      string `json:"date"`
	Processed bool   `json:"processed"`
}

type FileRow struct {
	ID        int64             `json:"id"`
	FileID    int64             `json:"file_id"`
	SheetName string            `json:"sheet_name"`
	RowIndex  int               `json:"row_index"`
	Data      map[string]string `json:"data"`
}

type SheetDTO struct {
	Name  string `json:"name"`
	Valid bool   `json:"valid"`
}

type ImportService struct {
	app           *application.App
	fileRepo      repository.FileRepository
	statementRepo repository.StatementRepository
	accrualRepo   repository.AccrualRepository
	ownerRepo     repository.OwnerRepository
}

func NewImportService(app *application.App, fileRepo repository.FileRepository, statementRepo repository.StatementRepository, accrualRepo repository.AccrualRepository, ownerRepo repository.OwnerRepository) *ImportService {
	return &ImportService{
		app:           app,
		fileRepo:      fileRepo,
		statementRepo: statementRepo,
		accrualRepo:   accrualRepo,
		ownerRepo:     ownerRepo,
	}
}

func (s *ImportService) SetApp(app *application.App) {
	s.app = app
}

func (s *ImportService) ImportFile(ctx context.Context) (*domain.ImportedFileRaw, error) {
	if s.app == nil {
		return nil, fmt.Errorf("app not initialized")
	}

	options := application.OpenFileDialogOptions{
		Title: "Select XLSX File",
		Filters: []application.FileFilter{
			{
				DisplayName: "Excel Files (*.xlsx)",
				Pattern:     "*.xlsx",
			},
		},
	}

	selection, err := s.app.Dialog.OpenFileWithOptions(&options).PromptForSingleSelection()
	if err != nil {
		slog.Error("Failed to open file dialog", "error", err)
		return nil, fmt.Errorf("failed to open file dialog: %w", err)
	}

	if selection == "" {
		slog.Info("File import cancelled by user")
		return nil, nil
	}

	slog.Info("Importing file", "path", selection)

	checksum, err := calculateChecksum(selection)
	if err != nil {
		return nil, fmt.Errorf("failed to calculate checksum: %w", err)
	}

	file := &domain.ImportedFileRaw{
		Filename: filepath.Base(selection),
		Checksum: checksum,
		Source:   selection,
	}

	// Validate input
	if err := validation.ValidateImportedFile(file); err != nil {
		slog.Warn("Imported file validation failed", "error", err)
		return nil, fmt.Errorf("VALIDATION_ERROR: %w", err)
	}

	slog.Info("Saving file metadata", "filename", file.Filename)
	if err := s.fileRepo.CreateFileRaw(ctx, file); err != nil {
		return nil, fmt.Errorf("failed to save file metadata: %w", err)
	}

	// Load raw data immediately
	f, err := excelize.OpenFile(selection)
	if err != nil {
		return nil, fmt.Errorf("failed to open excel file: %w", err)
	}
	defer f.Close()

	for i, sheetName := range f.GetSheetList() {
		sheet := &domain.FileSheetRaw{
			FileID:     file.ID,
			SheetName:  sheetName,
			SheetIndex: i,
		}
		if err := s.fileRepo.CreateSheetRaw(ctx, sheet); err != nil {
			slog.Error("Failed to create sheet", "error", err, "sheet", sheetName)
			continue
		}

		rows, err := f.GetRows(sheetName)
		if err != nil {
			slog.Warn("Failed to get rows", "error", err, "sheet", sheetName)
			continue
		}

		for rowIndex, row := range rows {
			cells := make(map[string]string)
			for colIndex, cell := range row {
				cells[fmt.Sprintf("%d", colIndex)] = cell
			}

			jsonData, err := json.Marshal(cells)
			if err != nil {
				slog.Error("failed to marshal row data", "error", err, "row", rowIndex)
			}
			rowRaw := &domain.SheetRowRaw{
				SheetID:  sheet.ID,
				RowIndex: rowIndex,
				RawCells: string(jsonData),
			}

			if err := s.fileRepo.CreateRowRaw(ctx, rowRaw); err != nil {
				slog.Error("Failed to create row", "error", err, "row", rowIndex)
			}
		}
	}

	slog.Info("File imported successfully", "id", file.ID, "name", file.Filename)
	return file, nil
}

func (s *ImportService) ProcessFile(ctx context.Context, fileID int64) error {
	slog.Info("Processing file", "fileID", fileID)

	// In a real app, we'd get the path from the DB. For now, we assume it's in the Source field.
	// This is a bit of a shortcut for the demo.
	files, err := s.fileRepo.GetFilesRaw(ctx)
	if err != nil {
		return err
	}

	var targetFile *domain.ImportedFileRaw
	for _, f := range files {
		if f.ID == fileID {
			targetFile = &f
			break
		}
	}

	if targetFile == nil {
		return fmt.Errorf("file not found: %d", fileID)
	}

	f, err := excelize.OpenFile(targetFile.Source)
	if err != nil {
		return fmt.Errorf("failed to open excel file: %w", err)
	}
	defer f.Close()

	for i, sheetName := range f.GetSheetList() {
		sheet := &domain.FileSheetRaw{
			FileID:     fileID,
			SheetName:  sheetName,
			SheetIndex: i,
		}
		if err := s.fileRepo.CreateSheetRaw(ctx, sheet); err != nil {
			slog.Error("Failed to create sheet", "error", err, "sheet", sheetName)
			continue
		}

		rows, err := f.GetRows(sheetName)
		if err != nil {
			slog.Warn("Failed to get rows", "error", err, "sheet", sheetName)
			continue
		}

		for rowIndex, row := range rows {
			cells := make(map[string]string)
			for colIndex, cell := range row {
				cells[fmt.Sprintf("%d", colIndex)] = cell
			}

			jsonData, err := json.Marshal(cells)
			if err != nil {
				slog.Error("failed to marshal row data", "error", err, "row", rowIndex)
			}
			rowRaw := &domain.SheetRowRaw{
				SheetID:  sheet.ID,
				RowIndex: rowIndex,
				RawCells: string(jsonData),
			}

			if err := s.fileRepo.CreateRowRaw(ctx, rowRaw); err != nil {
				slog.Error("Failed to create row", "error", err, "row", rowIndex)
			}
		}
	}

	slog.Info("File processed successfully", "fileID", fileID)

	if strings.Contains(strings.ToLower(targetFile.Filename), "нарахування") {
		return s.ProcessAccrualFile(ctx, fileID, nil)
	}

	filenameLower := strings.ToLower(targetFile.Filename)
	if strings.Contains(filenameLower, "відомість") && strings.Contains(filenameLower, "311") {
		return s.ProcessStatementFile(ctx, fileID, nil)
	}

	return nil
}

func (s *ImportService) ProcessFileSheets(ctx context.Context, fileID int64, sheetNames []string) error {
	slog.Info("Processing file sheets", "fileID", fileID, "sheets", sheetNames)

	// In a real app, we'd get the path from the DB. For now, we assume it's in the Source field.
	files, err := s.fileRepo.GetFilesRaw(ctx)
	if err != nil {
		return err
	}

	var targetFile *domain.ImportedFileRaw
	for _, f := range files {
		if f.ID == fileID {
			targetFile = &f
			break
		}
	}

	if targetFile == nil {
		return fmt.Errorf("file not found: %d", fileID)
	}

	if strings.Contains(strings.ToLower(targetFile.Filename), "нарахування") {
		return s.ProcessAccrualFile(ctx, fileID, sheetNames)
	}

	filenameLower := strings.ToLower(targetFile.Filename)
	if strings.Contains(filenameLower, "відомість") && strings.Contains(filenameLower, "311") {
		return s.ProcessStatementFile(ctx, fileID, sheetNames)
	}

	return nil
}

func (s *ImportService) GetImports(ctx context.Context) ([]ImportedFile, error) {
	files, err := s.fileRepo.GetFilesRaw(ctx)
	if err != nil {
		return nil, err
	}

	var result []ImportedFile
	for _, f := range files {
		result = append(result, ImportedFile{
			ID:        f.ID,
			Name:      f.Filename,
			Date:      f.UploadedAt.Format("2006-01-02 15:04:05"),
			Processed: s.hasAccruals(ctx, f.ID),
		})
	}
	return result, nil
}

func (s *ImportService) hasAccruals(ctx context.Context, fileID int64) bool {
	records, err := s.accrualRepo.GetAccrualRecords(ctx, fileID)
	if err != nil {
		return false
	}
	return len(records) > 0
}

func (s *ImportService) DeleteFile(ctx context.Context, id int64) error {
	slog.Info("Deleting file", "id", id)
	return s.fileRepo.DeleteFileRaw(ctx, id)
}

func (s *ImportService) GetFileSheets(ctx context.Context, fileID int64) ([]SheetDTO, error) {
	sheets, err := s.fileRepo.GetSheetsRaw(ctx, fileID)
	if err != nil {
		return nil, err
	}

	var result []SheetDTO
	for _, sheet := range sheets {
		valid := false
		// Fetch first 20 rows to check for headers
		rows, err := s.fileRepo.GetRowsRawWithLimit(ctx, sheet.ID, 20)
		if err == nil && len(rows) > 0 {
			valid = s.validateSheetStructure(rows)
		}

		result = append(result, SheetDTO{
			Name:  sheet.SheetName,
			Valid: valid,
		})
	}
	return result, nil
}

func (s *ImportService) validateSheetStructure(rows []domain.SheetRowRaw) bool {
	return s.isAccrualSheet(rows) || isStatement311Sheet(rows)
}

func (s *ImportService) isAccrualSheet(rows []domain.SheetRowRaw) bool {
	requiredHeaders := []string{"ПІБ", "Внески", "Сплачено"}
	for _, row := range rows {
		var cells map[string]string
		if err := json.Unmarshal([]byte(row.RawCells), &cells); err != nil {
			continue
		}

		foundCount := 0
		for _, header := range requiredHeaders {
			headerFound := false
			for _, cellValue := range cells {
				if strings.Contains(strings.ToLower(cellValue), strings.ToLower(header)) {
					headerFound = true
					break
				}
			}
			if headerFound {
				foundCount++
			}
		}

		if foundCount == len(requiredHeaders) {
			return true
		}
	}
	return false
}

func (s *ImportService) GetSheetRows(ctx context.Context, fileID int64, sheetName string) ([]FileRow, error) {
	sheets, err := s.fileRepo.GetSheetsRaw(ctx, fileID)
	if err != nil {
		return nil, err
	}

	var targetSheetID int64 = -1
	for _, sheet := range sheets {
		if sheet.SheetName == sheetName {
			targetSheetID = sheet.ID
			break
		}
	}

	if targetSheetID == -1 {
		return nil, fmt.Errorf("sheet not found: %s", sheetName)
	}

	rows, err := s.fileRepo.GetRowsRaw(ctx, targetSheetID)
	if err != nil {
		return nil, err
	}

	var result []FileRow
	for _, row := range rows {
		var data map[string]string
		if err := json.Unmarshal([]byte(row.RawCells), &data); err != nil {
			slog.Error("Failed to unmarshal row data", "error", err, "rowID", row.ID)
			continue
		}
		result = append(result, FileRow{
			ID:        row.ID,
			FileID:    fileID,
			SheetName: sheetName,
			RowIndex:  row.RowIndex,
			Data:      data,
		})
	}
	return result, nil
}

func (s *ImportService) UpdateRow(ctx context.Context, rowID int64, data map[string]string) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return fmt.Errorf("failed to marshal row data: %w", err)
	}
	return s.fileRepo.UpdateRowRaw(ctx, rowID, string(jsonData))
}

func calculateChecksum(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}

	return hex.EncodeToString(h.Sum(nil)), nil
}
