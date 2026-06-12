package auth

import (
	"context"
	"database/sql"
	"strings"

	"qtera-taskflow/be/internal/models"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) CreateUser(ctx context.Context, name, email, passwordHash string) (models.User, error) {
	var u models.User
	err := r.db.QueryRowContext(ctx, `
INSERT INTO users (name, email, password_hash)
VALUES ($1, $2, $3)
RETURNING id, name, email, role, job_title, bio, is_active, created_at, updated_at, deleted_at
`, name, email, passwordHash).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.JobTitle, &u.Bio, &u.IsActive, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt)
	return u, err
}

func (r *Repository) FindByEmail(ctx context.Context, email string) (models.User, string, error) {
	var u models.User
	var passwordHash string
	err := r.db.QueryRowContext(ctx, `
SELECT id, name, email, password_hash, role, job_title, bio, is_active, created_at, updated_at, deleted_at
FROM users
WHERE email = $1 AND deleted_at IS NULL
`, strings.ToLower(email)).Scan(&u.ID, &u.Name, &u.Email, &passwordHash, &u.Role, &u.JobTitle, &u.Bio, &u.IsActive, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt)
	return u, passwordHash, err
}

func (r *Repository) FindByID(ctx context.Context, id string) (models.User, error) {
	var u models.User
	err := r.db.QueryRowContext(ctx, `
SELECT id, name, email, role, job_title, bio, is_active, created_at, updated_at, deleted_at
FROM users
WHERE id = $1 AND deleted_at IS NULL
`, id).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.JobTitle, &u.Bio, &u.IsActive, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt)
	return u, err
}

func (r *Repository) PasswordHashByID(ctx context.Context, id string) (string, error) {
	var passwordHash string
	err := r.db.QueryRowContext(ctx, `
SELECT password_hash
FROM users
WHERE id = $1 AND deleted_at IS NULL
`, id).Scan(&passwordHash)
	return passwordHash, err
}

func (r *Repository) UpdateProfile(ctx context.Context, id, name, jobTitle, bio string) (models.User, error) {
	var u models.User
	err := r.db.QueryRowContext(ctx, `
UPDATE users
SET name = $1, job_title = NULLIF($2, ''), bio = NULLIF($3, ''), updated_at = NOW()
WHERE id = $4 AND deleted_at IS NULL
RETURNING id, name, email, role, job_title, bio, is_active, created_at, updated_at, deleted_at
`, name, jobTitle, bio, id).Scan(&u.ID, &u.Name, &u.Email, &u.Role, &u.JobTitle, &u.Bio, &u.IsActive, &u.CreatedAt, &u.UpdatedAt, &u.DeletedAt)
	return u, err
}

func (r *Repository) UpdatePassword(ctx context.Context, id, passwordHash string) error {
	_, err := r.db.ExecContext(ctx, `
UPDATE users SET password_hash = $1, updated_at = NOW()
WHERE id = $2 AND deleted_at IS NULL
`, passwordHash, id)
	return err
}
