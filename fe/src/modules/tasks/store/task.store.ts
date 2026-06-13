import { defineStore } from 'pinia'
import { ref } from 'vue'
import { taskApi } from '../api/task.api'
import type { Task, CreateTaskPayload } from '../types/task.types'

export const useTaskStore = defineStore('nx-tasks', () => {
  const tasks       = ref<Task[]>([])
  const currentTask = ref<Task | null>(null)
  const loading     = ref(false)
  const error       = ref<string | null>(null)
  const total       = ref(0)
  const summary     = ref<Record<string, number>>({
    todo: 0, in_progress: 0, review: 0, done: 0,
  })

  async function fetchTasks(params: Record<string, unknown> = {}) {
    loading.value = true; error.value = null
    try {
      const res   = await taskApi.list(params)
      tasks.value = res.data.data ?? []
      total.value = res.data.meta?.total ?? 0
    } catch (e: unknown) {
      const err = e as { response?: { data?: { message?: string } } }
      error.value = err?.response?.data?.message ?? 'Failed to load tasks'
    } finally { loading.value = false }
  }

  async function fetchTask(id: string) {
    loading.value = true
    try {
      const res = await taskApi.get(id)
      currentTask.value = res.data.data
    } finally { loading.value = false }
  }

  async function fetchSummary() {
    try {
      const res     = await taskApi.summary()
      summary.value = res.data.data
    } catch {}
  }

  async function createTask(data: CreateTaskPayload) {
    const res = await taskApi.create(data)
    tasks.value.unshift(res.data.data)
    total.value++
    return res.data.data
  }

  async function updateTask(id: string, data: Partial<CreateTaskPayload>) {
    const res = await taskApi.update(id, data)
    const idx = tasks.value.findIndex(t => t.id === id)
    if (idx > -1) tasks.value[idx] = res.data.data
    return res.data.data
  }

  async function deleteTask(id: string) {
    await taskApi.delete(id)
    tasks.value = tasks.value.filter(t => t.id !== id)
    total.value = Math.max(0, total.value - 1)
  }

  return {
    tasks, currentTask, loading, error, total, summary,
    fetchTasks, fetchTask, fetchSummary, createTask, updateTask, deleteTask,
  }
})