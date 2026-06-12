package projects

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"qtera-taskflow/be/internal/models"
	"qtera-taskflow/be/pkg/pagination"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) List(ctx context.Context, page pagination.Page, status string) ([]models.Project, int64, error) {
	// 1. Bangun kondisi WHERE dan parameter-nya (hanya untuk filter)
	whereArgs := []any{}
	where := "deleted_at IS NULL"

	if status != "" {
		whereArgs = append(whereArgs, status)
		where += fmt.Sprintf(" AND status = $%d", len(whereArgs))
	}
	if page.Search != "" {
		whereArgs = append(whereArgs, "%"+page.Search+"%")
		where += fmt.Sprintf(" AND name ILIKE $%d", len(whereArgs))
	}

	// 2. Hitung total (menggunakan whereArgs saja)
	var total int64
	countQuery := "SELECT COUNT(*) FROM projects WHERE " + where
	err := r.db.QueryRowContext(ctx, countQuery, whereArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 3. Siapkan parameter untuk query data (whereArgs + limit + offset)
	queryArgs := append([]any{}, whereArgs...) // copy whereArgs
	queryArgs = append(queryArgs, page.Limit, page.Offset)

	// 4. Query data dengan ORDER BY, LIMIT, OFFSET
	query := fmt.Sprintf(`
        SELECT id, name, description, status, owner_id, due_date, created_at, updated_at, deleted_at
        FROM projects
        WHERE %s
        ORDER BY %s %s
        LIMIT $%d OFFSET $%d
    `, where, page.SortBy, page.SortDir, len(queryArgs)-1, len(queryArgs))

	rows, err := r.db.QueryContext(ctx, query, queryArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []models.Project{}
	for rows.Next() {
		var item models.Project
		if err := rows.Scan(&item.ID, &item.Name, &item.Description, &item.Status, &item.OwnerID, &item.DueDate, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

func (r *Repository) Create(ctx context.Context, input CreateProjectRequest, ownerID string) (models.Project, error) {
	var item models.Project
	err := r.db.QueryRowContext(ctx, `
INSERT INTO projects (name, description, status, owner_id, due_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, name, description, status, owner_id, due_date, created_at, updated_at, deleted_at
`, strings.TrimSpace(input.Name), strings.TrimSpace(input.Description), statusOr(input.Status, "active"), ownerID, parseDate(input.DueDate)).
		Scan(&item.ID, &item.Name, &item.Description, &item.Status, &item.OwnerID, &item.DueDate, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt)
	return item, err
}

func (r *Repository) Get(ctx context.Context, id string) (models.Project, error) {
	var item models.Project
	err := r.db.QueryRowContext(ctx, `
SELECT id, name, description, status, owner_id, due_date, created_at, updated_at, deleted_at
FROM projects
WHERE id = $1 AND deleted_at IS NULL
`, id).Scan(&item.ID, &item.Name, &item.Description, &item.Status, &item.OwnerID, &item.DueDate, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt)
	return item, err
}

func (r *Repository) Update(ctx context.Context, id string, input UpdateProjectRequest) (models.Project, error) {
	var item models.Project
	err := r.db.QueryRowContext(ctx, `
UPDATE projects
SET name = $1, description = $2, status = $3, due_date = $4, updated_at = NOW()
WHERE id = $5 AND deleted_at IS NULL
RETURNING id, name, description, status, owner_id, due_date, created_at, updated_at, deleted_at
`, strings.TrimSpace(input.Name), strings.TrimSpace(input.Description), statusOr(input.Status, "active"), parseDate(input.DueDate), id).
		Scan(&item.ID, &item.Name, &item.Description, &item.Status, &item.OwnerID, &item.DueDate, &item.CreatedAt, &item.UpdatedAt, &item.DeletedAt)
	return item, err
}

func (r *Repository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE projects SET deleted_at = NOW(), updated_at = NOW() WHERE id = $1 AND deleted_at IS NULL`, id)
	return err
}

func statusOr(value, fallback string) string {
	allowed := map[string]bool{"planning": true, "active": true, "paused": true, "done": true}
	if allowed[value] {
		return value
	}
	return fallback
}
