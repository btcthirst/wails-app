package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/btcthirst/osbb-accounting/internal/domain"
)

type SQLiteFileRepository struct {
	db *sql.DB
}

func NewSQLiteFileRepository(db *sql.DB) *SQLiteFileRepository {
	return &SQLiteFileRepository{db: db}
}

func (r *SQLiteFileRepository) CreateFileRaw(ctx context.Context, file *domain.ImportedFileRaw) error {
	query := `INSERT INTO imported_files_raw (filename, checksum, source) VALUES (?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query, file.Filename, file.Checksum, file.Source)
	if err != nil {
		return fmt.Errorf("failed to insert file raw: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	file.ID = id
	return nil
}

func (r *SQLiteFileRepository) GetFilesRaw(ctx context.Context) ([]domain.ImportedFileRaw, error) {
	query := `SELECT id, filename, checksum, uploaded_at, source FROM imported_files_raw ORDER BY uploaded_at DESC`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query files raw: %w", err)
	}
	defer rows.Close()

	var files []domain.ImportedFileRaw
	for rows.Next() {
		var f domain.ImportedFileRaw
		if err := rows.Scan(&f.ID, &f.Filename, &f.Checksum, &f.UploadedAt, &f.Source); err != nil {
			return nil, fmt.Errorf("failed to scan file raw: %w", err)
		}
		files = append(files, f)
	}
	return files, nil
}

func (r *SQLiteFileRepository) GetFileRaw(ctx context.Context, id int64) (*domain.ImportedFileRaw, error) {
	query := `SELECT id, filename, checksum, uploaded_at, source FROM imported_files_raw WHERE id = ?`
	row := r.db.QueryRowContext(ctx, query, id)

	var f domain.ImportedFileRaw
	if err := row.Scan(&f.ID, &f.Filename, &f.Checksum, &f.UploadedAt, &f.Source); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("file not found: %w", err)
		}
		return nil, fmt.Errorf("failed to scan file raw: %w", err)
	}
	return &f, nil
}

func (r *SQLiteFileRepository) CreateSheetRaw(ctx context.Context, sheet *domain.FileSheetRaw) error {
	query := `INSERT INTO file_sheets_raw (file_id, sheet_name, sheet_index) VALUES (?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query, sheet.FileID, sheet.SheetName, sheet.SheetIndex)
	if err != nil {
		return fmt.Errorf("failed to insert sheet raw: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	sheet.ID = id
	return nil
}

func (r *SQLiteFileRepository) GetSheetsRaw(ctx context.Context, fileID int64) ([]domain.FileSheetRaw, error) {
	query := `SELECT id, file_id, sheet_name, sheet_index FROM file_sheets_raw WHERE file_id = ? ORDER BY sheet_index`
	rows, err := r.db.QueryContext(ctx, query, fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to query sheets raw: %w", err)
	}
	defer rows.Close()

	var sheets []domain.FileSheetRaw
	for rows.Next() {
		var s domain.FileSheetRaw
		if err := rows.Scan(&s.ID, &s.FileID, &s.SheetName, &s.SheetIndex); err != nil {
			return nil, fmt.Errorf("failed to scan sheet raw: %w", err)
		}
		sheets = append(sheets, s)
	}
	return sheets, nil
}

func (r *SQLiteFileRepository) CreateRowRaw(ctx context.Context, row *domain.SheetRowRaw) error {
	query := `INSERT INTO sheet_rows_raw (sheet_id, row_index, raw_cells, checksum) VALUES (?, ?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query, row.SheetID, row.RowIndex, row.RawCells, row.Checksum)
	if err != nil {
		return fmt.Errorf("failed to insert row raw: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	row.ID = id
	return nil
}

func (r *SQLiteFileRepository) GetRowsRaw(ctx context.Context, sheetID int64) ([]domain.SheetRowRaw, error) {
	query := `SELECT id, sheet_id, row_index, raw_cells, checksum, created_at FROM sheet_rows_raw WHERE sheet_id = ? ORDER BY row_index`
	rows, err := r.db.QueryContext(ctx, query, sheetID)
	if err != nil {
		return nil, fmt.Errorf("failed to query rows raw: %w", err)
	}
	defer rows.Close()

	var result []domain.SheetRowRaw
	for rows.Next() {
		var row domain.SheetRowRaw
		if err := rows.Scan(&row.ID, &row.SheetID, &row.RowIndex, &row.RawCells, &row.Checksum, &row.CreatedAt); err != nil {
			return nil, fmt.Errorf("failed to scan row raw: %w", err)
		}
		result = append(result, row)
	}
	return result, nil
}

func (r *SQLiteFileRepository) GetRowsRawWithLimit(ctx context.Context, sheetID int64, limit int) ([]domain.SheetRowRaw, error) {
	query := `SELECT id, sheet_id, row_index, raw_cells FROM sheet_rows_raw WHERE sheet_id = ? ORDER BY row_index ASC LIMIT ?`
	rows, err := r.db.QueryContext(ctx, query, sheetID, limit)
	if err != nil {
		return nil, fmt.Errorf("failed to query sheet rows: %w", err)
	}
	defer rows.Close()

	var result []domain.SheetRowRaw
	for rows.Next() {
		var row domain.SheetRowRaw
		err := rows.Scan(&row.ID, &row.SheetID, &row.RowIndex, &row.RawCells)
		if err != nil {
			return nil, fmt.Errorf("failed to scan sheet row: %w", err)
		}
		result = append(result, row)
	}
	return result, nil
}

func (r *SQLiteFileRepository) DeleteFileRaw(ctx context.Context, id int64) error {
	query := `DELETE FROM imported_files_raw WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("failed to delete file raw: %w", err)
	}
	return nil
}

func (r *SQLiteFileRepository) UpdateRowRaw(ctx context.Context, rowID int64, rawCells string) error {
	query := `UPDATE sheet_rows_raw SET raw_cells = ? WHERE id = ?`
	_, err := r.db.ExecContext(ctx, query, rawCells, rowID)
	if err != nil {
		return fmt.Errorf("failed to update row raw: %w", err)
	}
	return nil
}
