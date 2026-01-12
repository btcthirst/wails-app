package repository

import (
	"context"

	"github.com/btcthirst/osbb-accounting/internal/domain"
)

type OwnerRepository interface {
	CreateOwner(ctx context.Context, owner *domain.Owner) (int64, error)
	UpdateOwner(ctx context.Context, owner *domain.Owner) error
	GetOwnerByFullName(ctx context.Context, fullName string) (*domain.Owner, error)
	GetOwners(ctx context.Context) ([]domain.Owner, error)
	AddOwnerAccount(ctx context.Context, ownerID int64, account string) error
	GetOwnerAccounts(ctx context.Context, ownerID int64) ([]string, error)
	DeleteOwnerAccounts(ctx context.Context, ownerID int64) error
	DeleteOwner(ctx context.Context, id int64) error
}
