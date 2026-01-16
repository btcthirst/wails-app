package repository

import (
	"context"

	"github.com/btcthirst/osbb-accounting/internal/domain"
)

type StatementRepository interface {
	CreateStatementRecord(ctx context.Context, statement *domain.StatementRecord) error
	GetStatementRecords(ctx context.Context, fileID int64) ([]domain.StatementRecord, error)
}
