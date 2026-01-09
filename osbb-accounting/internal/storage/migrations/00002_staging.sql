-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS imported_files_staging (
id INTEGER PRIMARY KEY AUTOINCREMENT,
raw_file_id INTEGER NOT NULL,
filepath TEXT,
file_size INTEGER,
status TEXT DEFAULT 'pending', -- pending | processing | completed | failed
processed_at DATETIME,
error_message TEXT,
metadata JSON,
FOREIGN KEY (raw_file_id) REFERENCES imported_files_raw(id)
);

CREATE TABLE IF NOT EXISTS staging_sheets (
id INTEGER PRIMARY KEY AUTOINCREMENT,
raw_sheet_id INTEGER NOT NULL,
detected_type TEXT, -- invoice, transaction, product
row_count INTEGER DEFAULT 0,
column_count INTEGER DEFAULT 0,
FOREIGN KEY (raw_sheet_id) REFERENCES file_sheets_raw(id)
);

CREATE TABLE IF NOT EXISTS staging_rows (
id INTEGER PRIMARY KEY AUTOINCREMENT,
raw_row_id INTEGER NOT NULL,
row_data JSON NOT NULL, -- нормалізовані значення
is_parsed BOOLEAN DEFAULT 0,
is_valid BOOLEAN DEFAULT 1,
entity_type TEXT, -- invoice, product
entity_id INTEGER, -- ID у domain table
parsed_at DATETIME,
created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
FOREIGN KEY (raw_row_id) REFERENCES sheet_rows_raw(id)
);

CREATE TABLE IF NOT EXISTS staging_row_errors (
id INTEGER PRIMARY KEY AUTOINCREMENT,
staging_row_id INTEGER NOT NULL,
error_message TEXT NOT NULL,
created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
FOREIGN KEY (staging_row_id) REFERENCES staging_rows(id) ON DELETE CASCADE
);

CREATE TABLE IF NOT EXISTS import_log (
id INTEGER PRIMARY KEY AUTOINCREMENT,
raw_file_id INTEGER NOT NULL,
entity_type TEXT,
total_rows INTEGER DEFAULT 0,
success_rows INTEGER DEFAULT 0,
failed_rows INTEGER DEFAULT 0,
started_at DATETIME DEFAULT CURRENT_TIMESTAMP,
completed_at DATETIME,
FOREIGN KEY (raw_file_id) REFERENCES imported_files_raw(id)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS imported_files_staging;
DROP TABLE IF EXISTS staging_sheets;
DROP TABLE IF EXISTS staging_rows;
DROP TABLE IF EXISTS staging_row_errors;
DROP TABLE IF EXISTS import_log;
-- +goose StatementEnd
