-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS owners (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    full_name TEXT NOT NULL,
    last_name TEXT,
    first_name TEXT,
    middle_name TEXT,
    phone TEXT,
    passport TEXT,
    additional_data TEXT,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS owner_accounts (
    owner_id INTEGER NOT NULL,
    personal_account TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (owner_id, personal_account),
    FOREIGN KEY (owner_id) REFERENCES owners(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_owners_full_name ON owners(full_name);
CREATE INDEX IF NOT EXISTS idx_owner_accounts_account ON owner_accounts(personal_account);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS owner_accounts;
DROP TABLE IF EXISTS owners;
-- +goose StatementEnd
