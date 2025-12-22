package persistence

import (
	"database/sql"
	"fmt"
)

// SQLiteOSBBRepository implements repository.OSBBRepository
type SQLiteOSBBRepository struct {
	db *sql.DB
}

func NewSQLiteOSBBRepository(db *sql.DB) *SQLiteOSBBRepository {
	return &SQLiteOSBBRepository{db: db}
}

func (r *SQLiteOSBBRepository) Count() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM osbbs WHERE deleted_at IS NULL").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count osbbs: %w", err)
	}
	return count, nil
}

// SQLiteApartmentRepository implements repository.ApartmentRepository
type SQLiteApartmentRepository struct {
	db *sql.DB
}

func NewSQLiteApartmentRepository(db *sql.DB) *SQLiteApartmentRepository {
	return &SQLiteApartmentRepository{db: db}
}

func (r *SQLiteApartmentRepository) Count() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM apartments WHERE deleted_at IS NULL").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count apartments: %w", err)
	}
	return count, nil
}

// SQLiteOwnerRepository implements repository.OwnerRepository
type SQLiteOwnerRepository struct {
	db *sql.DB
}

func NewSQLiteOwnerRepository(db *sql.DB) *SQLiteOwnerRepository {
	return &SQLiteOwnerRepository{db: db}
}

func (r *SQLiteOwnerRepository) Count() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM owners WHERE deleted_at IS NULL").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count owners: %w", err)
	}
	return count, nil
}

// SQLiteUserRepository implements repository.UserRepository
type SQLiteUserRepository struct {
	db *sql.DB
}

func NewSQLiteUserRepository(db *sql.DB) *SQLiteUserRepository {
	return &SQLiteUserRepository{db: db}
}

func (r *SQLiteUserRepository) Count() (int64, error) {
	var count int64
	err := r.db.QueryRow("SELECT COUNT(*) FROM users WHERE deleted_at IS NULL").Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("failed to count users: %w", err)
	}
	return count, nil
}
