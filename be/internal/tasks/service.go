package tasks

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

// List mengembalikan daftar task dan total data
func (s *Service) List(ctx context.Context, page pagination.Page, status, priority, projectID string) ([]models.Task, int64, error) {
	return s.repo.List(ctx, page, status, priority, projectID)
}

// Create menambahkan task baru
func (s *Service) Create(ctx context.Context, input CreateTaskRequest, createdBy string) (models.Task, error) {
	return s.repo.Create(ctx, input, createdBy)
}

// Get mengambil satu task berdasarkan ID
func (s *Service) Get(ctx context.Context, id string) (models.Task, error) {
	return s.repo.Get(ctx, id)
}

// Update mengubah task, dengan pengecekan hak akses
func (s *Service) Update(ctx context.Context, id string, input UpdateTaskRequest, userID, role string) (models.Task, error) {
	task, err := s.repo.Get(ctx, id)
	if err != nil {
		return models.Task{}, err
	}
	if !canEdit(task, userID, role) {
		return models.Task{}, ErrForbidden
	}
	return s.repo.Update(ctx, id, input)
}

// Delete menghapus task secara soft delete, dengan pengecekan hak akses
func (s *Service) Delete(ctx context.Context, id, userID, role string) error {
	task, err := s.repo.Get(ctx, id)
	if err != nil {
		return err
	}
	if !canEdit(task, userID, role) {
		return ErrForbidden
	}
	return s.repo.Delete(ctx, id)
}

// Summary mengembalikan ringkasan jumlah task per status
func (s *Service) Summary(ctx context.Context) (Summary, error) {
	return s.repo.Summary(ctx)
}

// canEdit menentukan apakah user boleh mengedit/menghapus task
func canEdit(task models.Task, userID, role string) bool {
	return role == "admin" || task.CreatedBy == userID || (task.AssigneeID != nil && *task.AssigneeID == userID)
}
