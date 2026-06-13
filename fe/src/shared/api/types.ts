export interface ApiResponse<T> {
  success: boolean
  message?: string
  data:    T
  errors?: unknown
}

export interface PaginatedResponse<T> {
  success: boolean
  data:    T[]
  meta: {
    page:        number
    limit:       number
    total:       number
    total_pages: number
  }
}