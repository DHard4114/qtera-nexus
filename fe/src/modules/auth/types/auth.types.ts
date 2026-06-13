export interface User {
  id:         string
  name:       string
  email:      string
  role:       'admin' | 'member'
  avatar_url: string
  job_title:  string
  bio:        string
  created_at: string
}

export interface LoginPayload    { email: string; password: string }
export interface RegisterPayload { name: string; email: string; password: string }
export interface AuthResponse    { user: User; token: string }