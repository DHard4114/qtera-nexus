package analytics

import "time"

type DashboardStats struct {
	TotalProjects  int64      `json:"total_projects"`
	TotalTasks     int64      `json:"total_tasks"`
	TasksDueToday  int64      `json:"tasks_due_today"`
	OverdueTasks   int64      `json:"overdue_tasks"`
	CompletionRate float64    `json:"completion_rate"`
	RecentActivity []Activity `json:"recent_activity"`
}

type Activity struct {
	ID         string    `json:"id"`
	UserName   string    `json:"user_name"`
	Action     string    `json:"action"`
	EntityType string    `json:"entity_type"`
	CreatedAt  time.Time `json:"created_at"`
}
