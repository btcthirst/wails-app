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

	"github.com/btcthirst/osbb-accounting/internal/domain"
	"github.com/btcthirst/osbb-accounting/internal/repository"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/xuri/excelize/v2"
)

type ImportService struct {
	app      *application.App
	fileRepo repository.FileRepository
}

func NewImportService(app *application.App, fileRepo repository.FileRepository) *ImportService {
	return &ImportService{
		app:      app,
		fileRepo: fileRepo,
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

	if err := s.fileRepo.CreateFileRaw(ctx, file); err != nil {
		return nil, fmt.Errorf("failed to save file metadata: %w", err)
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

			jsonData, _ := json.Marshal(cells)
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
	return nil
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
