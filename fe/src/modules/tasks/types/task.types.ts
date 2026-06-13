export interface Task {
  id:           string
  title:        string
  description:  string
  status:       'todo' | 'in_progress' | 'review' | 'done'
  priority:     'low' | 'medium' | 'high'
  due_date?:    string
  project_id?:  string
  assigned_to?: string
  created_by?:  string
  created_at:   string
  updated_at:   string
}

export interface CreateTaskPayload {
  title:        string
  description:  string
  status:       string
  priority:     string
  due_date?:    string
  project_id?:  string | null
  assigned_to?: string | null
}