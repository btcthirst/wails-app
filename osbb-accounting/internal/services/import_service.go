package services

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"path/filepath"
	"time"

	"github.com/btcthirst/osbb-accounting/internal/db"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/xuri/excelize/v2"
)

type ImportedFile struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Date      string `json:"date"`
	Path      string `json:"path"`
	Processed bool   `json:"processed"`
}

type FileRow struct {
	ID        int64             `json:"id"`
	FileID    int64             `json:"file_id"`
	SheetName string            `json:"sheet_name"`
	RowIndex  int               `json:"row_index"`
	Data      map[string]string `json:"data"`
}

type ImportService struct {
	app *application.App
}

func NewImportService(app *application.App) *ImportService {
	return &ImportService{
		app: app,
	}
}

func (s *ImportService) SetApp(app *application.App) {
	s.app = app
}

func (s *ImportService) ImportFile() (*ImportedFile, error) {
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
		return nil, err
	}

	if selection == "" {
		slog.Info("File import cancelled by user")
		return nil, nil // User cancelled
	}

	slog.Info("Importing file", "path", selection)

	file := ImportedFile{
		Name:      filepath.Base(selection),
		Date:      time.Now().Format("2006-01-02 15:04:05"),
		Path:      selection,
		Processed: false,
	}

	res, err := db.DB.Exec(
		"INSERT INTO imported_files (name, date, path, processed) VALUES (?, ?, ?, ?)",
		file.Name, file.Date, file.Path, file.Processed,
	)
	if err != nil {
		slog.Error("Failed to insert imported file into database", "error", err, "file", file.Name)
		return nil, err
	}

	file.ID, _ = res.LastInsertId()
	slog.Info("File imported successfully", "id", file.ID, "name", file.Name)

	return &file, nil
}

func (s *ImportService) GetImports() ([]ImportedFile, error) {
	rows, err := db.DB.Query("SELECT id, name, date, path, processed FROM imported_files ORDER BY id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var imports []ImportedFile
	for rows.Next() {
		var f ImportedFile
		if err := rows.Scan(&f.ID, &f.Name, &f.Date, &f.Path, &f.Processed); err != nil {
			return nil, err
		}
		imports = append(imports, f)
	}
	return imports, nil
}

func (s *ImportService) ProcessFile(fileID int64) error {
	slog.Info("Processing file", "fileID", fileID)
	var path string
	err := db.DB.QueryRow("SELECT path FROM imported_files WHERE id = ?", fileID).Scan(&path)
	if err != nil {
		slog.Error("Failed to get file path from database", "error", err, "fileID", fileID)
		return err
	}

	f, err := excelize.OpenFile(path)
	if err != nil {
		slog.Error("Failed to open excel file", "error", err, "path", path)
		return err
	}
	defer f.Close()

	// Start transaction
	tx, err := db.DB.Begin()
	if err != nil {
		slog.Error("Failed to start transaction", "error", err)
		return err
	}
	defer tx.Rollback()

	// Clear existing rows if any
	_, err = tx.Exec("DELETE FROM file_rows WHERE file_id = ?", fileID)
	if err != nil {
		slog.Error("Failed to clear existing rows", "error", err, "fileID", fileID)
		return err
	}

	for _, sheet := range f.GetSheetList() {
		slog.Debug("Processing sheet", "sheet", sheet, "fileID", fileID)
		rows, err := f.GetRows(sheet)
		if err != nil {
			slog.Warn("Failed to get rows from sheet", "error", err, "sheet", sheet)
			continue
		}

		for i, row := range rows {
			rowData := make(map[string]string)
			for j, cell := range row {
				rowData[fmt.Sprintf("%d", j)] = cell
			}

			jsonData, err := json.Marshal(rowData)
			if err != nil {
				slog.Warn("Failed to marshal row data", "error", err, "row", i, "sheet", sheet)
				continue
			}

			_, err = tx.Exec(
				"INSERT INTO file_rows (file_id, sheet_name, row_index, data) VALUES (?, ?, ?, ?)",
				fileID, sheet, i, string(jsonData),
			)
			if err != nil {
				slog.Error("Failed to insert row into database", "error", err, "row", i, "sheet", sheet)
				return err
			}
		}
	}

	_, err = tx.Exec("UPDATE imported_files SET processed = 1 WHERE id = ?", fileID)
	if err != nil {
		slog.Error("Failed to update file status", "error", err, "fileID", fileID)
		return err
	}

	if err := tx.Commit(); err != nil {
		slog.Error("Failed to commit transaction", "error", err)
		return err
	}

	slog.Info("File processed successfully", "fileID", fileID)
	return nil
}

func (s *ImportService) GetFileRows(fileID int64) ([]FileRow, error) {
	rows, err := db.DB.Query("SELECT id, file_id, sheet_name, row_index, data FROM file_rows WHERE file_id = ? ORDER BY row_index ASC", fileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fileRows []FileRow
	for rows.Next() {
		var r FileRow
		var jsonData string
		if err := rows.Scan(&r.ID, &r.FileID, &r.SheetName, &r.RowIndex, &jsonData); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(jsonData), &r.Data); err != nil {
			return nil, err
		}
		fileRows = append(fileRows, r)
	}
	return fileRows, nil
}

func (s *ImportService) GetFileSheets(fileID int64) ([]string, error) {
	rows, err := db.DB.Query("SELECT DISTINCT sheet_name FROM file_rows WHERE file_id = ? ORDER BY id", fileID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sheets []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		sheets = append(sheets, name)
	}
	return sheets, nil
}

func (s *ImportService) GetSheetRows(fileID int64, sheetName string) ([]FileRow, error) {
	rows, err := db.DB.Query("SELECT id, file_id, sheet_name, row_index, data FROM file_rows WHERE file_id = ? AND sheet_name = ? ORDER BY row_index", fileID, sheetName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var fileRows []FileRow
	for rows.Next() {
		var r FileRow
		var jsonData string
		if err := rows.Scan(&r.ID, &r.FileID, &r.SheetName, &r.RowIndex, &jsonData); err != nil {
			return nil, err
		}
		if err := json.Unmarshal([]byte(jsonData), &r.Data); err != nil {
			return nil, err
		}
		fileRows = append(fileRows, r)
	}
	return fileRows, nil
}

func (s *ImportService) UpdateRow(rowID int64, data map[string]string) error {
	jsonData, err := json.Marshal(data)
	if err != nil {
		return err
	}

	_, err = db.DB.Exec("UPDATE file_rows SET data = ? WHERE id = ?", string(jsonData), rowID)
	return err
}
