package sqlite

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/btcthirst/osbb-accounting/internal/domain"
)

type SQLiteStatementRepository struct {
	db *sql.DB
}

func NewSQLiteStatementRepository(db *sql.DB) *SQLiteStatementRepository {
	return &SQLiteStatementRepository{db: db}
}

func (r *SQLiteStatementRepository) CreateStatementRecord(ctx context.Context, statement *domain.StatementRecord) error {
	query := `INSERT INTO statements (file_id, sheet_name, sequence_number, vendor, date, debit_acc_311_amount, debit_turnover, credit_311_to_debit_313, credit_311_to_debit_63, credit_311_to_debit_641, credit_311_to_debit_641_1, credit_311_to_debit_651, credit_311_to_debit_94, credit_turnover, month, year
	) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	res, err := r.db.ExecContext(ctx, query,
		statement.FileID, statement.SheetName, statement.SequenceNumber, statement.Vendor, statement.Date, statement.DebitAcc311Amount, statement.DebitTurnover, statement.Credit311ToDebit313, statement.Credit311ToDebit63, statement.Credit311ToDebit641, statement.Credit311ToDebit641_1, statement.Credit311ToDebit651, statement.Credit311ToDebit94, statement.CreditTurnover,
		statement.Month, statement.Year,
	)
	if err != nil {
		return fmt.Errorf("failed to insert statement: %w", err)
	}
	id, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to get last insert id: %w", err)
	}
	statement.ID = id
	return nil
}

func (r *SQLiteStatementRepository) GetStatementRecords(ctx context.Context, fileID int64) ([]domain.StatementRecord, error) {
	query := `SELECT 
		id, file_id, sheet_name, sequence_number, vendor, date, debit_acc_311_amount, debit_turnover, credit_311_to_debit_313, credit_311_to_debit_63, credit_311_to_debit_641, credit_311_to_debit_641_1, credit_311_to_debit_651, credit_311_to_debit_94, credit_turnover, month, year, created_at 
	FROM statements WHERE file_id = ?`
	rows, err := r.db.QueryContext(ctx, query, fileID)
	if err != nil {
		return nil, fmt.Errorf("failed to query statements: %w", err)
	}
	defer rows.Close()

	var result []domain.StatementRecord
	for rows.Next() {
		var rec domain.StatementRecord
		err := rows.Scan(
			&rec.ID, &rec.FileID, &rec.SheetName, &rec.SequenceNumber, &rec.Vendor, &rec.Date, &rec.DebitAcc311Amount, &rec.DebitTurnover, &rec.Credit311ToDebit313, &rec.Credit311ToDebit63, &rec.Credit311ToDebit641, &rec.Credit311ToDebit641_1, &rec.Credit311ToDebit651, &rec.Credit311ToDebit94, &rec.CreditTurnover, &rec.Month, &rec.Year, &rec.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan statement: %w", err)
		}
		result = append(result, rec)
	}
	return result, nil
}
