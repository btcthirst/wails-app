package domain

import "time"

type ImportedFileStaging struct {
	ID           int64      `json:"id"`
	RawFileID    int64      `json:"raw_file_id"`
	Filepath     string     `json:"filepath"`
	FileSize     int64      `json:"file_size"`
	Status       string     `json:"status"`
	ProcessedAt  *time.Time `json:"processed_at"`
	ErrorMessage string     `json:"error_message"`
	Metadata     string     `json:"metadata"` // JSON string
}

type StagingSheet struct {
	ID           int64  `json:"id"`
	RawSheetID   int64  `json:"raw_sheet_id"`
	DetectedType string `json:"detected_type"`
	RowCount     int    `json:"row_count"`
	ColumnCount  int    `json:"column_count"`
}

type StagingRow struct {
	ID         int64      `json:"id"`
	RawRowID   int64      `json:"raw_row_id"`
	RowData    string     `json:"row_data"` // JSON string
	IsParsed   bool       `json:"is_parsed"`
	IsValid    bool       `json:"is_valid"`
	EntityType string     `json:"entity_type"`
	EntityID   int64      `json:"entity_id"`
	ParsedAt   *time.Time `json:"parsed_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

type StagingRowError struct {
	ID           int64     `json:"id"`
	StagingRowID int64     `json:"staging_row_id"`
	ErrorMessage string    `json:"error_message"`
	CreatedAt    time.Time `json:"created_at"`
}

type ImportLog struct {
	ID          int64      `json:"id"`
	RawFileID   int64      `json:"raw_file_id"`
	EntityType  string     `json:"entity_type"`
	TotalRows   int        `json:"total_rows"`
	SuccessRows int        `json:"success_rows"`
	FailedRows  int        `json:"failed_rows"`
	StartedAt   time.Time  `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
}
