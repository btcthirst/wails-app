-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS accruals (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    file_id INTEGER NOT NULL,
    sheet_name TEXT NOT NULL,
    apartment_number TEXT NOT NULL,
    owner_name TEXT,
    personal_account TEXT,
    area REAL,
    benefit_percent REAL,
    benefit_area REAL,
    tariff REAL,
    accrued REAL,
    benefits REAL,
    subsidies REAL,
    recalculation REAL,
    total_to_pay REAL,
    payment REAL,
    debt_opening REAL,
    credit_opening REAL,
    debt_closing REAL,
    credit_closing REAL,
    month INTEGER,
    year INTEGER,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (file_id) REFERENCES imported_files_raw(id) ON DELETE CASCADE
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS accruals;
-- +goose StatementEnd
