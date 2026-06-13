import { defineStore } from 'pinia'
import { ref } from 'vue'
import { projectApi } from '../api/project.api'
import type { Project, CreateProjectPayload } from '../types/project.types'

export const useProjectStore = defineStore('nx-projects', () => {
  const projects       = ref<Project[]>([])
  const currentProject = ref<Project | null>(null)
  const loading        = ref(false)
  const error          = ref<string | null>(null)
  const total          = ref(0)

  async function fetchProjects(params: Record<string, unknown> = {}) {
    loading.value = true; error.value = null
    try {
      const res      = await projectApi.list(params)
      projects.value = res.data.data ?? []
      total.value    = res.data.meta?.total ?? 0
    } catch (e: unknown) {
      const err = e as { response?: { data?: { message?: string } } }
      error.value = err?.response?.data?.message ?? 'Failed to load projects'
    } finally { loading.value = false }
  }

  async function fetchProject(id: string) {
    loading.value = true
    try {
      const res = await projectApi.get(id)
      currentProject.value = res.data.data
    } finally { loading.value = false }
  }

  async function createProject(data: CreateProjectPayload) {
    const res = await projectApi.create(data)
    projects.value.unshift(res.data.data)
    total.value++
    return res.data.data
  }

  async function updateProject(id: string, data: Partial<CreateProjectPayload>) {
    const res = await projectApi.update(id, data)
    const idx = projects.value.findIndex(p => p.id === id)
    if (idx > -1) projects.value[idx] = res.data.data
    if (currentProject.value?.id === id) currentProject.value = res.data.data
    return res.data.data
  }

  async function deleteProject(id: string) {
    await projectApi.delete(id)
    projects.value = projects.value.filter(p => p.id !== id)
    total.value = Math.max(0, total.value - 1)
  }

  return {
    projects, currentProject, loading, error, total,
    fetchProjects, fetchProject, createProject, updateProject, deleteProject,
  }
})