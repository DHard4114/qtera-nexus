import { apiClient } from '@/shared/api/client'
import type { ApiResponse } from '@/shared/api/types'
import type { AuthResponse, LoginPayload, RegisterPayload, User } from '../types/auth.types'

export const authApi = {
  login:    (d: LoginPayload)    => apiClient.post<ApiResponse<AuthResponse>>('/api/v1/auth/login', d),
  register: (d: RegisterPayload) => apiClient.post<ApiResponse<AuthResponse>>('/api/v1/auth/register', d),
  me:       ()                   => apiClient.get<ApiResponse<User>>('/api/v1/auth/me'),
}