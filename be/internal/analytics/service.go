package analytics

import (
	"context"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) Stats(ctx context.Context) (DashboardStats, error) {
	return s.repo.GetStats(ctx)
}
