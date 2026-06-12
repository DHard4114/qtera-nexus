package tasks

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

// List mengembalikan daftar task dan total record (tanpa paginasi)
func (r *Repository) List(ctx context.Context, page pagination.Page, status, priority, projectID string) ([]models.Task, int64, error) {
	// 1. Bangun WHERE clause dan parameter filter (tanpa limit/offset)
	whereArgs := []any{}
	where := "t.deleted_at IS NULL"

	if status != "" {
		whereArgs = append(whereArgs, status)
		where += fmt.Sprintf(" AND t.status = $%d", len(whereArgs))
	}
	if priority != "" {
		whereArgs = append(whereArgs, priority)
		where += fmt.Sprintf(" AND t.priority = $%d", len(whereArgs))
	}
	if projectID != "" {
		whereArgs = append(whereArgs, projectID)
		where += fmt.Sprintf(" AND t.project_id = $%d", len(whereArgs))
	}
	if page.Search != "" {
		whereArgs = append(whereArgs, "%"+page.Search+"%")
		where += fmt.Sprintf(" AND t.title ILIKE $%d", len(whereArgs))
	}

	// 2. Hitung total record (tanpa LIMIT/OFFSET)
	var total int64
	countQuery := "SELECT COUNT(*) FROM tasks t WHERE " + where
	err := r.db.QueryRowContext(ctx, countQuery, whereArgs...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}
	if total == 0 {
		return []models.Task{}, 0, nil
	}

	// 3. Siapkan parameter untuk query data (filter + limit + offset)
	dataArgs := append([]any{}, whereArgs...)
	dataArgs = append(dataArgs, page.Limit, page.Offset)

	// 4. Query data dengan ORDER BY, LIMIT, OFFSET
	query := fmt.Sprintf(`
		SELECT t.id, t.project_id, p.name, t.assignee_id, t.title, t.description,
		       t.status, t.priority, t.due_date, t.position, t.created_by,
		       t.created_at, t.updated_at, t.deleted_at
		FROM tasks t
		LEFT JOIN projects p ON p.id = t.project_id
		WHERE %s
		ORDER BY %s %s
		LIMIT $%d OFFSET $%d
	`, where, page.SortBy, page.SortDir, len(dataArgs)-1, len(dataArgs))

	rows, err := r.db.QueryContext(ctx, query, dataArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	items := []models.Task{}
	for rows.Next() {
		var item models.Task
		if err := scanTask(rows, &item); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, total, rows.Err()
}

// Create menambahkan task baru
func (r *Repository) Create(ctx context.Context, input CreateTaskRequest, createdBy string) (models.Task, error) {
	var item models.Task
	err := r.db.QueryRowContext(ctx, `
		INSERT INTO tasks (project_id, assignee_id, title, description, status, priority, due_date, position, created_by)
		VALUES (NULLIF($1, '')::uuid, NULLIF($2, '')::uuid, $3, $4, $5, $6, $7, $8, $9)
		RETURNING id, project_id, NULL::text, assignee_id, title, description, status, priority,
		          due_date, position, created_by, created_at, updated_at, deleted_at
	`, ptrValue(input.ProjectID), ptrValue(input.AssigneeID),
		strings.TrimSpace(input.Title), strings.TrimSpace(input.Description),
		statusOr(input.Status, "todo"), priorityOr(input.Priority, "medium"),
		parseDate(input.DueDate), input.Position, createdBy).
		Scan(&item.ID, &item.ProjectID, &item.ProjectName, &item.AssigneeID,
			&item.Title, &item.Description, &item.Status, &item.Priority,
			&item.DueDate, &item.Position, &item.CreatedBy,
			&item.CreatedAt, &item.UpdatedAt, &item.DeletedAt)
	return item, err
}

// Get mengambil satu task berdasarkan ID
func (r *Repository) Get(ctx context.Context, id string) (models.Task, error) {
	var item models.Task
	err := r.db.QueryRowContext(ctx, `
		SELECT t.id, t.project_id, p.name, t.assignee_id, t.title, t.description,
		       t.status, t.priority, t.due_date, t.position, t.created_by,
		       t.created_at, t.updated_at, t.deleted_at
		FROM tasks t
		LEFT JOIN projects p ON p.id = t.project_id
		WHERE t.id = $1 AND t.deleted_at IS NULL
	`, id).Scan(&item.ID, &item.ProjectID, &item.ProjectName, &item.AssigneeID,
		&item.Title, &item.Description, &item.Status, &item.Priority,
		&item.DueDate, &item.Position, &item.CreatedBy,
		&item.CreatedAt, &item.UpdatedAt, &item.DeletedAt)
	return item, err
}

// Update mengubah data task
func (r *Repository) Update(ctx context.Context, id string, input UpdateTaskRequest) (models.Task, error) {
	var item models.Task
	err := r.db.QueryRowContext(ctx, `
		UPDATE tasks
		SET project_id = NULLIF($1, '')::uuid,
		    assignee_id = NULLIF($2, '')::uuid,
		    title = $3,
		    description = $4,
		    status = $5,
		    priority = $6,
		    due_date = $7,
		    position = $8,
		    updated_at = NOW()
		WHERE id = $9 AND deleted_at IS NULL
		RETURNING id, project_id, NULL::text, assignee_id, title, description, status, priority,
		          due_date, position, created_by, created_at, updated_at, deleted_at
	`, ptrValue(input.ProjectID), ptrValue(input.AssigneeID),
		strings.TrimSpace(input.Title), strings.TrimSpace(input.Description),
		statusOr(input.Status, "todo"), priorityOr(input.Priority, "medium"),
		parseDate(input.DueDate), input.Position, id).
		Scan(&item.ID, &item.ProjectID, &item.ProjectName, &item.AssigneeID,
			&item.Title, &item.Description, &item.Status, &item.Priority,
			&item.DueDate, &item.Position, &item.CreatedBy,
			&item.CreatedAt, &item.UpdatedAt, &item.DeletedAt)
	return item, err
}

// Delete melakukan soft delete task
func (r *Repository) Delete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `
		UPDATE tasks SET deleted_at = NOW(), updated_at = NOW()
		WHERE id = $1 AND deleted_at IS NULL
	`, id)
	return err
}

// Summary mengembalikan ringkasan jumlah task per status dan overdue
func (r *Repository) Summary(ctx context.Context) (Summary, error) {
	var s Summary
	err := r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) FILTER (WHERE status = 'todo') AS todo,
			COUNT(*) FILTER (WHERE status = 'in_progress') AS in_progress,
			COUNT(*) FILTER (WHERE status = 'review') AS review,
			COUNT(*) FILTER (WHERE status = 'done') AS done,
			COUNT(*) FILTER (WHERE due_date < NOW() AND status <> 'done') AS overdue
		FROM tasks
		WHERE deleted_at IS NULL
	`).Scan(&s.Todo, &s.InProgress, &s.Review, &s.Done, &s.Overdue)
	return s, err
}

// Helper functions ============================================================

type rowScanner interface {
	Scan(dest ...any) error
}

func scanTask(rows rowScanner, item *models.Task) error {
	return rows.Scan(
		&item.ID, &item.ProjectID, &item.ProjectName, &item.AssigneeID,
		&item.Title, &item.Description, &item.Status, &item.Priority,
		&item.DueDate, &item.Position, &item.CreatedBy,
		&item.CreatedAt, &item.UpdatedAt, &item.DeletedAt,
	)
}

func statusOr(value, fallback string) string {
	allowed := map[string]bool{"todo": true, "in_progress": true, "review": true, "done": true}
	if allowed[value] {
		return value
	}
	return fallback
}

func priorityOr(value, fallback string) string {
	allowed := map[string]bool{"low": true, "medium": true, "high": true, "urgent": true}
	if allowed[value] {
		return value
	}
	return fallback
}
