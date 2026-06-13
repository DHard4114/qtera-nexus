export interface Project {
  id:          string
  title:       string
  description: string
  status:      'active' | 'on_hold' | 'completed' | 'archived'
  color:       string
  owner_id:    string
  task_count:  number
  created_at:  string
  updated_at:  string
}

export interface CreateProjectPayload {
  title:       string
  description: string
  status:      string
  color:       string
}