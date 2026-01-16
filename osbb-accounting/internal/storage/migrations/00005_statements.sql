-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS statements (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL,
    sheet_name TEXT NOT NULL,
    sequence_number TEXT,
    vendor TEXT,
    date TEXT,
    debit_acc_311_amount TEXT,
    debit_turnover TEXT,
    credit_311_to_debit_313 TEXT,
    credit_311_to_debit_63 TEXT,
    credit_311_to_debit_641 TEXT,
    credit_311_to_debit_641_1 TEXT,
    credit_311_to_debit_651 TEXT,
    credit_311_to_debit_94 TEXT,
    credit_turnover TEXT,
    month INTEGER,
    year INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (file_id) REFERENCES imported_files_raw(id) ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS statements;
-- +goose StatementEnd
