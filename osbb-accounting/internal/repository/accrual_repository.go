package repository

import (
	"context"

	"github.com/btcthirst/osbb-accounting/internal/domain"
)

type AccrualRepository interface {
	CreateAccrualRecord(ctx context.Context, record *domain.AccrualRecord) error
	GetAccrualRecords(ctx context.Context, fileID int64) ([]domain.AccrualRecord, error)
}
