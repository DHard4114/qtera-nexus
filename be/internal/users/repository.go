package users

import (
	"context"
	"database/sql"

	"qtera-taskflow/be/internal/models"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context) ([]models.User, error) {
	rows, err := r.db.QueryContext(ctx, `
SELECT id, name, email, role, job_title, bio, is_active, created_at, updated_at, deleted_at
FROM users
WHERE deleted_at IS NULL
ORDER BY created_at DESC
`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	items := []models.User{}
	for rows.Next() {
		var item models.User
		if err := rows.Scan(&item.ID, &item.Name, &item.Email, &item.Role, &item.JobTitle, &item.Bio, &item.IsActive, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, rows.Err()
}

func (r *Repository) Get(ctx context.Context, id string) (models.User, error) {
	var item models.User
	err := r.db.QueryRowContext(ctx, `
SELECT id, name, email, role, job_title, bio, is_active, created_at, updated_at, deleted_at
FROM users
WHERE id = $1 AND deleted_at IS NULL
`, id).Scan(&item.ID, &item.Name, &item.Email, &item.Role, &item.JobTitle, &item.Bio, &item.IsActive, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt)
	return item, err
}
