package service

import (
	"context"
	"log/slog"
	"wails-app/internal/domain/repository"
)

// DashboardStats holds the summary statistics for the dashboard.
type DashboardStats struct {
	TotalOSBBs      int64 `json:"total_osbbs"`
	TotalApartments int64 `json:"total_apartments"`
	TotalOwners     int64 `json:"total_owners"`
	TotalUsers      int64 `json:"total_users"`
}

// DashboardService provides methods for the dashboard.
type DashboardService struct {
	ctx           context.Context
	logger        *slog.Logger
	osbbRepo      repository.OSBBRepository
	apartmentRepo repository.ApartmentRepository
	ownerRepo     repository.OwnerRepository
	userRepo      repository.UserRepository
}

// NewDashboardService creates a new DashboardService.
func NewDashboardService(
	logger *slog.Logger,
	osbbRepo repository.OSBBRepository,
	apartmentRepo repository.ApartmentRepository,
	ownerRepo repository.OwnerRepository,
	userRepo repository.UserRepository,
) *DashboardService {
	return &DashboardService{
		logger:        logger,
		osbbRepo:      osbbRepo,
		apartmentRepo: apartmentRepo,
		ownerRepo:     ownerRepo,
		userRepo:      userRepo,
	}
}

// Startup is called when the app starts.
func (s *DashboardService) Startup(ctx context.Context) {
	s.ctx = ctx
}

// GetStats returns the dashboard statistics.
func (s *DashboardService) GetStats() (*DashboardStats, error) {
	s.logger.Info("Getting dashboard stats")

	osbbCount, err := s.osbbRepo.Count()
	if err != nil {
		s.logger.Error("Failed to count OSBBs", "error", err)
		return nil, err
	}

	apartmentCount, err := s.apartmentRepo.Count()
	if err != nil {
		s.logger.Error("Failed to count Apartments", "error", err)
		return nil, err
	}

	ownerCount, err := s.ownerRepo.Count()
	if err != nil {
		s.logger.Error("Failed to count Owners", "error", err)
		return nil, err
	}

	userCount, err := s.userRepo.Count()
	if err != nil {
		s.logger.Error("Failed to count Users", "error", err)
		return nil, err
	}

	return &DashboardStats{
		TotalOSBBs:      osbbCount,
		TotalApartments: apartmentCount,
		TotalOwners:     ownerCount,
		TotalUsers:      userCount,
	}, nil
}
