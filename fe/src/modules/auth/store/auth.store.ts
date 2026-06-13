import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { authApi } from '../api/auth.api'
import type { User, LoginPayload, RegisterPayload } from '../types/auth.types'

export const useAuthStore = defineStore('nx-auth', () => {
  const user  = ref<User | null>(null)
  const token = ref<string | null>(localStorage.getItem('nx_token'))

  const isAuthenticated = computed(() => !!token.value)
  const isAdmin         = computed(() => user.value?.role === 'admin')

  async function login(payload: LoginPayload) {
    const res = await authApi.login(payload)
    set(res.data.data)
  }

  async function register(payload: RegisterPayload) {
    const res = await authApi.register(payload)
    set(res.data.data)
  }

  async function fetchMe() {
    try {
      const res = await authApi.me()
      user.value = res.data.data
    } catch {
      logout()
    }
  }

  function set({ user: u, token: t }: { user: User; token: string }) {
    user.value  = u
    token.value = t
    localStorage.setItem('nx_token', t)
  }

  function logout() {
    user.value  = null
    token.value = null
    localStorage.removeItem('nx_token')
  }

  return { user, token, isAuthenticated, isAdmin, login, register, fetchMe, logout }
})