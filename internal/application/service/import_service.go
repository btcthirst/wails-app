package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/xuri/excelize/v2"
)

// SheetData represents data from a single Excel sheet.
type SheetData struct {
	Name string     `json:"name"`
	Rows [][]string `json:"rows"`
}

// XLSXData represents the entire Excel file data.
type XLSXData struct {
	FileName string      `json:"file_name"`
	Sheets   []SheetData `json:"sheets"`
}

// ImportService provides methods for importing data.
type ImportService struct {
	ctx    context.Context
	logger *slog.Logger
}

// NewImportService creates a new ImportService.
func NewImportService(logger *slog.Logger) *ImportService {
	return &ImportService{
		logger: logger,
	}
}

// Startup is called when the app starts.
func (s *ImportService) Startup(ctx context.Context) {
	s.ctx = ctx
}

// OpenAndReadXLSX opens a file dialog, reads the selected XLSX file, and returns its data.
func (s *ImportService) OpenAndReadXLSX() (*XLSXData, error) {
	s.logger.Info("Opening file dialog")

	// Open file dialog
	filePath, err := runtime.OpenFileDialog(s.ctx, runtime.OpenDialogOptions{
		Title: "Виберіть XLSX файл",
		Filters: []runtime.FileFilter{
			{
				DisplayName: "Excel Files (*.xlsx)",
				Pattern:     "*.xlsx",
			},
		},
	})

	if err != nil {
		s.logger.Error("Failed to open file dialog", "error", err)
		return nil, fmt.Errorf("failed to open file dialog: %w", err)
	}

	if filePath == "" {
		s.logger.Info("File selection cancelled")
		return nil, fmt.Errorf("file selection cancelled")
	}

	s.logger.Info("Reading XLSX file", "path", filePath)

	// Open XLSX file
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		s.logger.Error("Failed to open XLSX file", "error", err)
		return nil, fmt.Errorf("failed to open XLSX file: %w", err)
	}
	defer f.Close()

	xlsxData := &XLSXData{
		FileName: filePath,
		Sheets:   []SheetData{},
	}

	// Read all sheets
	for _, sheetName := range f.GetSheetList() {
		rows, err := f.GetRows(sheetName)
		if err != nil {
			s.logger.Error("Failed to read sheet", "sheet", sheetName, "error", err)
			continue
		}

		xlsxData.Sheets = append(xlsxData.Sheets, SheetData{
			Name: sheetName,
			Rows: rows,
		})
	}

	s.logger.Info("Successfully read XLSX file", "sheets", len(xlsxData.Sheets))

	return xlsxData, nil
}
