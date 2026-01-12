package repository

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/btcthirst/osbb-accounting/internal/domain"
)

type SQLiteOwnerRepository struct {
	db *sql.DB
}

func NewSQLiteOwnerRepository(db *sql.DB) *SQLiteOwnerRepository {
	return &SQLiteOwnerRepository{db: db}
}

func (r *SQLiteOwnerRepository) CreateOwner(ctx context.Context, owner *domain.Owner) (int64, error) {
	query := `INSERT INTO owners (full_name, last_name, first_name, middle_name, phone, passport, additional_data) 
              VALUES (?, ?, ?, ?, ?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query, owner.FullName, owner.LastName, owner.FirstName, owner.MiddleName, owner.Phone, owner.Passport, owner.AdditionalData)
	if err != nil {
		return 0, fmt.Errorf("failed to insert owner: %w", err)
	}
	return res.LastInsertId()
}

func (r *SQLiteOwnerRepository) UpdateOwner(ctx context.Context, owner *domain.Owner) error {
	query := `UPDATE owners SET full_name=?, last_name=?, first_name=?, middle_name=?, phone=?, passport=?, additional_data=?, updated_at=CURRENT_TIMESTAMP 
              WHERE id=?`
	_, err := r.db.ExecContext(ctx, query, owner.FullName, owner.LastName, owner.FirstName, owner.MiddleName, owner.Phone, owner.Passport, owner.AdditionalData, owner.ID)
	if err != nil {
		return fmt.Errorf("failed to update owner: %w", err)
	}
	return nil
}

func (r *SQLiteOwnerRepository) GetOwnerByFullName(ctx context.Context, fullName string) (*domain.Owner, error) {
	query := `SELECT id, full_name, last_name, first_name, middle_name, phone, passport, additional_data FROM owners WHERE full_name = ?`
	row := r.db.QueryRowContext(ctx, query, fullName)

	var owner domain.Owner
	var lastName, firstName, middleName, phone, passport, additionalData sql.NullString

	err := row.Scan(&owner.ID, &owner.FullName, &lastName, &firstName, &middleName, &phone, &passport, &additionalData)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan owner: %w", err)
	}

	owner.LastName = lastName.String
	owner.FirstName = firstName.String
	owner.MiddleName = middleName.String
	owner.Phone = phone.String
	owner.Passport = passport.String
	owner.AdditionalData = additionalData.String

	return &owner, nil
}

func (r *SQLiteOwnerRepository) GetOwners(ctx context.Context) ([]domain.Owner, error) {
	query := `SELECT id, full_name, last_name, first_name, middle_name, phone, passport, additional_data FROM owners ORDER BY full_name`
	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to query owners: %w", err)
	}
	defer rows.Close()

	var result []domain.Owner
	for rows.Next() {
		var owner domain.Owner
		var lastName, firstName, middleName, phone, passport, additionalData sql.NullString
		err := rows.Scan(&owner.ID, &owner.FullName, &lastName, &firstName, &middleName, &phone, &passport, &additionalData)
		if err != nil {
			return nil, fmt.Errorf("failed to scan owner: %w", err)
		}
		owner.LastName = lastName.String
		owner.FirstName = firstName.String
		owner.MiddleName = middleName.String
		owner.Phone = phone.String
		owner.Passport = passport.String
		owner.AdditionalData = additionalData.String
		result = append(result, owner)
	}
	return result, nil
}

func (r *SQLiteOwnerRepository) AddOwnerAccount(ctx context.Context, ownerID int64, account string) error {
	query := `INSERT OR IGNORE INTO owner_accounts (owner_id, personal_account) VALUES (?, ?)`
	_, err := r.db.ExecContext(ctx, query, ownerID, account)
	if err != nil {
		return fmt.Errorf("failed to link account to owner: %w", err)
	}
	return nil
}

func (r *SQLiteOwnerRepository) GetOwnerAccounts(ctx context.Context, ownerID int64) ([]string, error) {
	query := `SELECT personal_account FROM owner_accounts WHERE owner_id = ?`
	rows, err := r.db.QueryContext(ctx, query, ownerID)
	if err != nil {
		return nil, fmt.Errorf("failed to query owner accounts: %w", err)
	}
	defer rows.Close()

	var result []string
	for rows.Next() {
		var account string
		if err := rows.Scan(&account); err != nil {
			return nil, err
		}
		result = append(result, account)
	}
	return result, nil
}

func (r *SQLiteOwnerRepository) DeleteOwnerAccounts(ctx context.Context, ownerID int64) error {
	query := `DELETE FROM owner_accounts WHERE owner_id = ?`
	_, err := r.db.ExecContext(ctx, query, ownerID)
	if err != nil {
		return fmt.Errorf("failed to delete owner accounts: %w", err)
	}
	return nil
}

func (r *SQLiteOwnerRepository) DeleteOwner(ctx context.Context, id int64) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	// Delete accounts first
	_, err = tx.ExecContext(ctx, "DELETE FROM owner_accounts WHERE owner_id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete owner accounts: %w", err)
	}

	// Delete owner
	_, err = tx.ExecContext(ctx, "DELETE FROM owners WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("failed to delete owner: %w", err)
	}

	return tx.Commit()
}
