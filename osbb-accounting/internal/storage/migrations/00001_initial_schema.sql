-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS imported_files_raw (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    filename TEXT NOT NULL,
    checksum TEXT NOT NULL,
    uploaded_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    source TEXT,
    UNIQUE (checksum)    
);

CREATE TABLE IF NOT EXISTS file_sheets_raw (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL,
    sheet_name TEXT NOT NULL,
    sheet_index INTEGER NOT NULL,
    FOREIGN KEY (file_id) REFERENCES imported_files_raw(id) ON DELETE CASCADE,
    UNIQUE (file_id, sheet_name)
);


CREATE TABLE IF NOT EXISTS sheet_columns_raw (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sheet_id INTEGER NOT NULL,
    col_key TEXT NOT NULL,       -- A, B, C або logical key
    col_header TEXT NOT NULL,    -- Заголовок з Excel
    col_type TEXT,               -- detected type
    col_order INTEGER,
    FOREIGN KEY (sheet_id) REFERENCES file_sheets_raw(id) ON DELETE CASCADE,
);

CREATE TABLE IF NOT EXISTS sheet_rows_raw (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    sheet_id INTEGER NOT NULL,
    row_index INTEGER NOT NULL,
    raw_cells JSON NOT NULL,     -- {"A":"100", "B":"=A1*2"}
    checksum TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (sheet_id) REFERENCES file_sheets_raw(id) ON DELETE CASCADE,
);

CREATE TABLE IF NOT EXISTS row_versions_raw (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    row_id INTEGER NOT NULL,
    raw_cells JSON NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (row_id) REFERENCES sheet_rows_raw(id) ON DELETE CASCADE,
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS row_versions_raw;
DROP TABLE IF EXISTS sheet_rows_raw;
DROP TABLE IF EXISTS sheet_columns_raw;
DROP TABLE IF EXISTS file_sheets_raw;
DROP TABLE IF EXISTS imported_files_raw;
-- +goose StatementEnd
