package projects

import (
	"context"
	"errors"

	"qtera-taskflow/be/internal/models"
	"qtera-taskflow/be/pkg/pagination"
)

var ErrForbidden = errors.New("forbidden")

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) List(ctx context.Context, page pagination.Page, status string) ([]models.Project, int64, error) {
	return s.repo.List(ctx, page, status)
}

func (s *Service) Create(ctx context.Context, input CreateProjectRequest, ownerID string) (models.Project, error) {
	return s.repo.Create(ctx, input, ownerID)
}

func (s *Service) Get(ctx context.Context, id string) (models.Project, error) {
	return s.repo.Get(ctx, id)
}

func (s *Service) Update(ctx context.Context, id string, input UpdateProjectRequest, userID, role string) (models.Project, error) {
	item, err := s.repo.Get(ctx, id)
	if err != nil {
		return models.Project{}, err
	}
	if role != "admin" && item.OwnerID != userID {
		return models.Project{}, ErrForbidden
	}
	return s.repo.Update(ctx, id, input)
}

func (s *Service) Delete(ctx context.Context, id, userID, role string) error {
	item, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if role != "admin" && item.OwnerID != userID {
		return ErrForbidden
	}
	return s.repo.Delete(ctx, id)
}
