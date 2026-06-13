import { apiClient } from '@/shared/api/client'
import type { ApiResponse, PaginatedResponse } from '@/shared/api/types'
import type { Project, CreateProjectPayload } from '../types/project.types'

export const projectApi = {
  list:   (params?: Record<string, unknown>) =>
    apiClient.get<PaginatedResponse<Project>>('/api/v1/projects', { params }),
  get:    (id: string) =>
    apiClient.get<ApiResponse<Project>>(`/api/v1/projects/${id}`),
  create: (data: CreateProjectPayload) =>
    apiClient.post<ApiResponse<Project>>('/api/v1/projects', data),
  update: (id: string, data: Partial<CreateProjectPayload>) =>
    apiClient.put<ApiResponse<Project>>(`/api/v1/projects/${id}`, data),
  delete: (id: string) =>
    apiClient.delete(`/api/v1/projects/${id}`),
}