package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/btcthirst/osbb-accounting/internal/domain"
)

type SQLiteAccrualRepository struct {
	db *sql.DB
}

func NewSQLiteAccrualRepository(db *sql.DB) *SQLiteAccrualRepository {
	return &SQLiteAccrualRepository{db: db}
}

func (r *SQLiteAccrualRepository) CreateAccrualRecord(ctx context.Context, record *domain.AccrualRecord) error {
	query := `INSERT INTO accruals (
		file_id, sheet_name, apartment_number, owner_name, personal_account, area, benefit_percent, benefit_area, tariff, 
		accrued, benefits, subsidies, recalculation, total_to_pay, 
		payment, debt_opening, credit_opening, debt_closing, credit_closing, month, year
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query,
		record.FileID, record.SheetName, record.ApartmentNumber, record.OwnerName, record.PersonalAccount, record.Area, record.BenefitPercent, record.BenefitArea, record.Tariff,
		record.Accrued, record.Benefits, record.Subsidies, record.Recalculation, record.TotalToPay,
		record.Payment, record.DebtOpening, record.CreditOpening, record.DebtClosing, record.CreditClosing, record.Month, record.Year,
	)
	if err != nil {
		return fmt.Errorf("failed to insert accrual record: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	record.ID = id
	return nil
}

func (r *SQLiteAccrualRepository) GetAccrualRecords(ctx context.Context, fileID int64) ([]domain.AccrualRecord, error) {
	query := `SELECT 
		id, file_id, sheet_name, apartment_number, owner_name, personal_account, area, benefit_percent, benefit_area, tariff, 
		accrued, benefits, subsidies, recalculation, total_to_pay, 
		payment, debt_opening, credit_opening, debt_closing, credit_closing, month, year, created_at 
	FROM accruals WHERE file_id = ?`
	rows, err := r.db.QueryContext(ctx, query, fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to query accrual records: %w", err)
	}
	defer rows.Close()

	var result []domain.AccrualRecord
	for rows.Next() {
		var rec domain.AccrualRecord
		err := rows.Scan(
			&rec.ID, &rec.FileID, &rec.SheetName, &rec.ApartmentNumber, &rec.OwnerName, &rec.PersonalAccount, &rec.Area, &rec.BenefitPercent, &rec.BenefitArea, &rec.Tariff,
			&rec.Accrued, &rec.Benefits, &rec.Subsidies, &rec.Recalculation, &rec.TotalToPay,
			&rec.Payment, &rec.DebtOpening, &rec.CreditOpening, &rec.DebtClosing, &rec.CreditClosing, &rec.Month, &rec.Year, &rec.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan accrual record: %w", err)
		}
		result = append(result, rec)
	}
	return result, nil
}
