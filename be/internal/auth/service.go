package auth

import (
	"context"
	"errors"
	"strings"

	"qtera-taskflow/be/internal/models"
	"qtera-taskflow/be/pkg/hash"
	token "qtera-taskflow/be/pkg/jwt"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInactiveUser       = errors.New("user is inactive")
)

type Service struct {
	repo      *Repository
	jwtSecret string
}

func NewService(repo *Repository, jwtSecret string) *Service {
	return &Service{repo: repo, jwtSecret: jwtSecret}
}

func (s *Service) Register(ctx context.Context, input RegisterRequest) (AuthResponse, error) {
	passwordHash, err := hash.Password(input.Password)
	if err != nil {
		return AuthResponse{}, err
	}
	u, err := s.repo.CreateUser(ctx, strings.TrimSpace(input.Name), strings.ToLower(strings.TrimSpace(input.Email)), passwordHash)
	if err != nil {
		return AuthResponse{}, err
	}
	return s.authResponse(u)
}

func (s *Service) Login(ctx context.Context, input LoginRequest) (AuthResponse, error) {
	u, passwordHash, err := s.repo.FindByEmail(ctx, strings.TrimSpace(input.Email))
	if err != nil || !hash.Verify(input.Password, passwordHash) {
		return AuthResponse{}, ErrInvalidCredentials
	}
	if !u.IsActive {
		return AuthResponse{}, ErrInactiveUser
	}
	return s.authResponse(u)
}

func (s *Service) Me(ctx context.Context, userID string) (models.User, error) {
	return s.repo.FindByID(ctx, userID)
}

func (s *Service) UpdateProfile(ctx context.Context, userID string, input ProfileRequest) (models.User, error) {
	return s.repo.UpdateProfile(ctx, userID, strings.TrimSpace(input.Name), strings.TrimSpace(input.JobTitle), strings.TrimSpace(input.Bio))
}

func (s *Service) ChangePassword(ctx context.Context, userID string, input ChangePasswordRequest) error {
	existingHash, err := s.repo.PasswordHashByID(ctx, userID)
	if err != nil || !hash.Verify(input.CurrentPassword, existingHash) {
		return ErrInvalidCredentials
	}
	newHash, err := hash.Password(input.NewPassword)
	if err != nil {
		return err
	}
	return s.repo.UpdatePassword(ctx, userID, newHash)
}

func (s *Service) authResponse(u models.User) (AuthResponse, error) {
	jwt, err := token.Generate(u.ID, u.Role, s.jwtSecret)
	if err != nil {
		return AuthResponse{}, err
	}
	return AuthResponse{User: u, Token: jwt}, nil
}
