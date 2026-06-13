import axios, { type AxiosInstance, type AxiosRequestConfig } from 'axios'

const BASE_URL = import.meta.env.VITE_API_BASE_URL || 'http://localhost:8080'

class ApiClient {
  private readonly http: AxiosInstance

  constructor() {
    this.http = axios.create({
      baseURL: BASE_URL,
      headers: { 'Content-Type': 'application/json' },
      timeout: 15_000,
    })

    this.http.interceptors.request.use(config => {
      const token = localStorage.getItem('nx_token')
      if (token) config.headers.Authorization = `Bearer ${token}`
      return config
    })

    this.http.interceptors.response.use(
      r => r,
      err => {
        if (err.response?.status === 401) {
          localStorage.removeItem('nx_token')
          window.location.href = '/login'
        }
        return Promise.reject(err)
      }
    )
  }

  get<T>(url: string, config?: AxiosRequestConfig)                          { return this.http.get<T>(url, config) }
  post<T>(url: string, data?: unknown, config?: AxiosRequestConfig)         { return this.http.post<T>(url, data, config) }
  put<T>(url: string, data?: unknown, config?: AxiosRequestConfig)          { return this.http.put<T>(url, data, config) }
  patch<T>(url: string, data?: unknown, config?: AxiosRequestConfig)        { return this.http.patch<T>(url, data, config) }
  delete<T>(url: string, config?: AxiosRequestConfig)                       { return this.http.delete<T>(url, config) }
}

export const apiClient = new ApiClient()