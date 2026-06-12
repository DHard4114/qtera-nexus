package analytics

import (
	"context"
	"database/sql"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

// GetStats mengambil semua data statistik dari database
func (r *Repository) GetStats(ctx context.Context) (DashboardStats, error) {
	var stats DashboardStats
	// Query statistik utama (total projects, tasks, due today, overdue, done tasks)
	err := r.db.QueryRowContext(ctx, `
		SELECT
			(SELECT COUNT(*) FROM projects WHERE deleted_at IS NULL) AS total_projects,
			(SELECT COUNT(*) FROM tasks WHERE deleted_at IS NULL) AS total_tasks,
			(SELECT COUNT(*) FROM tasks WHERE due_date::date = CURRENT_DATE AND deleted_at IS NULL) AS tasks_due_today,
			(SELECT COUNT(*) FROM tasks WHERE due_date < NOW() AND status != 'done' AND deleted_at IS NULL) AS overdue_tasks	
	`).Scan(
		&stats.TotalProjects,
		&stats.TotalTasks,
		&stats.TasksDueToday,
		&stats.OverdueTasks,
		// &stats.CompletionRate, // sementara, nanti dihitung ulang
	)
	if err != nil {
		return DashboardStats{}, err
	}

	// Hitung completion rate (karena tidak bisa scan float64 langsung dari dua kolom)
	var totalTasks, doneTasks int64
	err = r.db.QueryRowContext(ctx, `
		SELECT
			COUNT(*) AS total_tasks,
			COUNT(*) FILTER (WHERE status = 'done') AS done_tasks
		FROM tasks
		WHERE deleted_at IS NULL
	`).Scan(&totalTasks, &doneTasks)
	if err != nil {
		return DashboardStats{}, err
	}
	if totalTasks > 0 {
		stats.CompletionRate = float64(doneTasks) / float64(totalTasks) * 100
	} else {
		stats.CompletionRate = 0
	}

	// Recent activity (10 aktivitas terakhir)
	rows, err := r.db.QueryContext(ctx, `
		SELECT id, COALESCE(u.name, 'System') AS user_name, action, entity_type, created_at
		FROM activity_logs al
		LEFT JOIN users u ON u.id = al.user_id
		ORDER BY created_at DESC
		LIMIT 10
	`)
	if err != nil {
		// Jika tabel activity_logs belum ada, beri slice kosong
		stats.RecentActivity = []Activity{}
	} else {
		defer rows.Close()
		activities := []Activity{}
		for rows.Next() {
			var act Activity
			if err := rows.Scan(&act.ID, &act.UserName, &act.Action, &act.EntityType, &act.CreatedAt); err != nil {
				continue
			}
			activities = append(activities, act)
		}
		stats.RecentActivity = activities
	}

	return stats, nil
}
