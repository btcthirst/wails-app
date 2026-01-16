package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/btcthirst/osbb-accounting/internal/domain"
	"github.com/btcthirst/osbb-accounting/internal/repository"
	"github.com/btcthirst/osbb-accounting/internal/validation"
)

type OwnerService struct {
	repo repository.OwnerRepository
}

func NewOwnerService(repo repository.OwnerRepository) *OwnerService {
	return &OwnerService{repo: repo}
}

func (s *OwnerService) GetOwners(ctx context.Context) ([]domain.Owner, error) {
	owners, err := s.repo.GetOwners(ctx)
	if err != nil {
		slog.Error("Failed to get owners", "error", err)
		return nil, err
	}

	// Enrich with accounts
	for i := range owners {
		accounts, err := s.repo.GetOwnerAccounts(ctx, owners[i].ID)
		if err != nil {
			slog.Warn("Failed to get owner accounts", "error", err, "ownerID", owners[i].ID)
			continue
		}
		owners[i].Accounts = accounts
	}

	return owners, nil
}

func (s *OwnerService) CreateOwner(ctx context.Context, owner domain.Owner) error {
	// Validate input
	if err := validation.ValidateOwner(&owner); err != nil {
		slog.Warn("Owner validation failed", "error", err)
		return fmt.Errorf("VALIDATION_ERROR: %w", err)
	}

	slog.Info("Creating owner", "name", owner.FullName)
	id, err := s.repo.CreateOwner(ctx, &owner)
	if err != nil {
		slog.Error("Failed to create owner", "error", err)
		return err
	}

	for _, account := range owner.Accounts {
		if err := s.repo.AddOwnerAccount(ctx, id, account); err != nil {
			slog.Error("Failed to add owner account", "error", err)
			// Continue adding other accounts even if one fails
		}
	}
	return nil
}

func (s *OwnerService) UpdateOwner(ctx context.Context, owner domain.Owner) error {
	// Validate input
	if err := validation.ValidateOwner(&owner); err != nil {
		slog.Warn("Owner validation failed", "error", err)
		return fmt.Errorf("VALIDATION_ERROR: %w", err)
	}

	slog.Info("Updating owner", "id", owner.ID)
	if err := s.repo.UpdateOwner(ctx, &owner); err != nil {
		slog.Error("Failed to update owner", "error", err)
		return err
	}

	// Update accounts: delete all and re-add
	if err := s.repo.DeleteOwnerAccounts(ctx, owner.ID); err != nil {
		slog.Error("Failed to delete owner accounts", "error", err)
		return err
	}

	for _, account := range owner.Accounts {
		if err := s.repo.AddOwnerAccount(ctx, owner.ID, account); err != nil {
			slog.Error("Failed to add owner account", "error", err)
		}
	}

	return nil
}

func (s *OwnerService) DeleteOwner(ctx context.Context, id int64) error {
	slog.Info("Deleting owner", "id", id)
	if err := s.repo.DeleteOwner(ctx, id); err != nil {
		slog.Error("Failed to delete owner", "error", err)
		return err
	}
	return nil
}
