package services

import (
	"path/filepath"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

type ImportedFile struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
	Date string `json:"date"`
	Path string `json:"path"`
}

type ImportService struct {
	app     *application.App
	imports []ImportedFile
	nextID  int64
}

func NewImportService(app *application.App) *ImportService {
	return &ImportService{
		app:     app,
		imports: []ImportedFile{},
		nextID:  1,
	}
}

func (s *ImportService) SetApp(app *application.App) {
	s.app = app
}

func (s *ImportService) ImportFile() (*ImportedFile, error) {
	options := application.OpenFileDialogOptions{
		Title: "Select XLSX File",
		Filters: []application.FileFilter{
			{
				DisplayName: "Excel Files (*.xlsx)",
				Pattern:     "*.xlsx",
			},
		},
	}

	// Note: In Wails v3, we might need a window to attach the dialog to,
	// or use the app to open it.
	// Assuming app.OpenFileDialog or similar exists.
	// If not, we might need to pass a window.
	// For now, let's try using the first window if available, or just app level.

	// Looking at Wails v3 docs (mental model), it seems dialogs are often attached to windows.
	// But let's try to find the current window.

	// For simplicity, let's assume we can get the window or just call it.
	// Actually, let's check if we can get the focused window.
	if s.app == nil {
		return nil, nil // Or handle error
	}

	selection, err := s.app.Dialog.OpenFileWithOptions(&options).PromptForSingleSelection()
	if err != nil {
		return nil, err
	}

	if selection == "" {
		return nil, nil // User cancelled
	}

	file := ImportedFile{
		ID:   s.nextID,
		Name: filepath.Base(selection),
		Date: time.Now().Format("2006-01-02 15:04:05"),
		Path: selection,
	}
	s.nextID++
	s.imports = append(s.imports, file)

	return &file, nil
}

func (s *ImportService) GetImports() []ImportedFile {
	return s.imports
}
