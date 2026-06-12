package tasks

import "time"

type CreateTaskRequest struct {
	ProjectID   *string `json:"project_id"`
	AssigneeID  *string `json:"assignee_id"`
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"due_date"`
	Position    int     `json:"position"`
}

type UpdateTaskRequest struct {
	ProjectID   *string `json:"project_id"`
	AssigneeID  *string `json:"assignee_id"`
	Title       string  `json:"title" binding:"required"`
	Description string  `json:"description"`
	Status      string  `json:"status"`
	Priority    string  `json:"priority"`
	DueDate     *string `json:"due_date"`
	Position    int     `json:"position"`
}

type Summary struct {
	Todo       int `json:"todo"`
	InProgress int `json:"in_progress"`
	Review     int `json:"review"`
	Done       int `json:"done"`
	Overdue    int `json:"overdue"`
}

func parseDate(value *string) *time.Time {
	if value == nil || *value == "" {
		return nil
	}
	if parsed, err := time.Parse(time.RFC3339, *value); err == nil {
		return &parsed
	}
	if parsed, err := time.Parse("2006-01-02", *value); err == nil {
		return &parsed
	}
	return nil
}

func ptrValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
