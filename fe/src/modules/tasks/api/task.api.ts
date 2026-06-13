import { apiClient } from '@/shared/api/client'
import type { ApiResponse, PaginatedResponse } from '@/shared/api/types'
import type { Task, CreateTaskPayload } from '../types/task.types'

export const taskApi = {
  list:    (params?: Record<string, unknown>) =>
    apiClient.get<PaginatedResponse<Task>>('/api/v1/tasks', { params }),
  get:     (id: string) =>
    apiClient.get<ApiResponse<Task>>(`/api/v1/tasks/${id}`),
  create:  (data: CreateTaskPayload) =>
    apiClient.post<ApiResponse<Task>>('/api/v1/tasks', data),
  update:  (id: string, data: Partial<CreateTaskPayload>) =>
    apiClient.put<ApiResponse<Task>>(`/api/v1/tasks/${id}`, data),
  delete:  (id: string) =>
    apiClient.delete(`/api/v1/tasks/${id}`),
  summary: () =>
    apiClient.get<ApiResponse<Record<string, number>>>('/api/v1/tasks/summary'),
}