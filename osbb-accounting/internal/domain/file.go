package domain

import "time"

type ImportedFileRaw struct {
	ID         int64     `json:"id"`
	Filename   string    `json:"filename"`
	Checksum   string    `json:"checksum"`
	UploadedAt time.Time `json:"uploaded_at"`
	Source     string    `json:"source"`
}

type FileSheetRaw struct {
	ID         int64  `json:"id"`
	FileID     int64  `json:"file_id"`
	SheetName  string `json:"sheet_name"`
	SheetIndex int    `json:"sheet_index"`
}

type SheetColumnRaw struct {
	ID        int64  `json:"id"`
	SheetID   int64  `json:"sheet_id"`
	ColKey    string `json:"col_key"`
	ColHeader string `json:"col_header"`
	ColType   string `json:"col_type"`
	ColOrder  int    `json:"col_order"`
}

type SheetRowRaw struct {
	ID        int64     `json:"id"`
	SheetID   int64     `json:"sheet_id"`
	RowIndex  int       `json:"row_index"`
	RawCells  string    `json:"raw_cells"` // JSON string
	Checksum  string    `json:"checksum"`
	CreatedAt time.Time `json:"created_at"`
}

type RowVersionRaw struct {
	ID        int64     `json:"id"`
	RowID     int64     `json:"row_id"`
	RawCells  string    `json:"raw_cells"` // JSON string
	CreatedAt time.Time `json:"created_at"`
}
