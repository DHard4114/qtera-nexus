package users

import (
	"context"
	"errors"
)

var ErrForbidden = errors.New("forbidden")

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// List mengembalikan slice UserResponse
func (s *Service) List(ctx context.Context, role string) ([]UserResponse, error) {
	if role != "admin" {
		return nil, ErrForbidden
	}
	users, err := s.repo.List(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]UserResponse, len(users))
	for i, u := range users {
		result[i] = UserResponse{
			ID:        u.ID,
			Name:      u.Name,
			Email:     u.Email,
			Role:      u.Role,
			JobTitle:  u.JobTitle,
			Bio:       u.Bio,
			IsActive:  u.IsActive,
			CreatedAt: u.CreatedAt,
			UpdatedAt: u.UpdatedAt,
		}
	}
	return result, nil
}

// Get mengembalikan UserResponse
func (s *Service) Get(ctx context.Context, id, role string) (UserResponse, error) {
	if role != "admin" {
		return UserResponse{}, ErrForbidden
	}
	u, err := s.repo.Get(ctx, id)
	if err != nil {
		return UserResponse{}, err
	}
	return UserResponse{
		ID:        u.ID,
		Name:      u.Name,
		Email:     u.Email,
		Role:      u.Role,
		JobTitle:  u.JobTitle,
		Bio:       u.Bio,
		IsActive:  u.IsActive,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}, nil
}
