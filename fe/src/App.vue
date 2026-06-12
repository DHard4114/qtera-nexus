<script setup>
import { computed, onMounted, reactive, ref } from 'vue'

const apiBase = (import.meta.env.VITE_API_BASE_URL || '').replace(/\/$/, '')
const token = ref(localStorage.getItem('qtera_token') || '')
const user = ref(JSON.parse(localStorage.getItem('qtera_user') || 'null'))
const activeView = ref('dashboard')
const authMode = ref('login')
const loading = ref(false)
const error = ref('')
const success = ref('')

const authForm = reactive({
  name: '',
  email: 'admin@nexus.com',
  password: 'admin123',
})

const profileForm = reactive({
  name: '',
  job_title: '',
  bio: '',
})

const projectForm = reactive({
  name: '',
  description: '',
  status: 'active',
  due_date: '',
})

const taskForm = reactive({
  title: '',
  description: '',
  project_id: '',
  status: 'todo',
  priority: 'medium',
  due_date: '',
})

const stats = ref({ projects: 0, tasks: 0, done: 0, overdue: 0 })
const projects = ref([])
const tasks = ref([])
const users = ref([])

const navItems = [
  { id: 'dashboard', label: 'Dashboard', icon: 'grid' },
  { id: 'projects', label: 'Projects', icon: 'folder' },
  { id: 'tasks', label: 'Tasks', icon: 'check' },
  { id: 'team', label: 'Team', icon: 'users' },
  { id: 'profile', label: 'Profile', icon: 'user' },
]

const taskColumns = [
  { id: 'todo', label: 'To do' },
  { id: 'in_progress', label: 'In progress' },
  { id: 'review', label: 'Review' },
  { id: 'done', label: 'Done' },
]

const priorityRank = { urgent: 0, high: 1, medium: 2, low: 3 }

const isAuthenticated = computed(() => Boolean(token.value && user.value))
const completionRate = computed(() => {
  if (!stats.value.tasks) return 0
  return Math.round((stats.value.done / stats.value.tasks) * 100)
})
const overdueTasks = computed(() => tasks.value.filter((task) => isOverdue(task)).length)
const activeProjects = computed(() => projects.value.filter((project) => project.status !== 'done').length)

onMounted(() => {
  if (isAuthenticated.value) {
    hydrateProfile()
    loadWorkspace()
  }
})

async function request(path, options = {}) {
  const headers = {
    'Content-Type': 'application/json',
    ...(options.headers || {}),
  }
  if (token.value) headers.Authorization = `Bearer ${token.value}`

  const response = await fetch(`${apiBase}${path}`, {
    ...options,
    headers,
  })
  const payload = await response.json().catch(() => ({}))
  if (!response.ok) {
    throw new Error(payload.message || 'Request failed')
  }
  return payload.data
}

async function authenticate() {
  clearMessages()
  loading.value = true
  try {
    const endpoint = authMode.value === 'login' ? '/api/v1/auth/login' : '/api/v1/auth/register'
    const body = authMode.value === 'login'
      ? { email: authForm.email, password: authForm.password }
      : { name: authForm.name, email: authForm.email, password: authForm.password }
    const data = await request(endpoint, {
      method: 'POST',
      body: JSON.stringify(body),
    })
    token.value = data.token
    user.value = data.user
    localStorage.setItem('qtera_token', data.token)
    localStorage.setItem('qtera_user', JSON.stringify(data.user))
    hydrateProfile()
    await loadWorkspace()
    success.value = 'Workspace ready.'
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

async function loadWorkspace() {
  clearMessages(false)
  loading.value = true
  try {
    const [statsData, projectData, taskData] = await Promise.all([
      request('/api/v1/analytics/stats'),
      request('/api/v1/projects'),
      request('/api/v1/tasks'),
    ])
    stats.value = statsData
    projects.value = projectData
    tasks.value = taskData
    if (user.value?.role === 'admin') {
      users.value = await request('/api/v1/users')
    }
  } catch (err) {
    error.value = err.message
  } finally {
    loading.value = false
  }
}

async function createProject() {
  if (!projectForm.name.trim()) return setError('Project name is required.')
  await mutate(async () => {
    await request('/api/v1/projects', {
      method: 'POST',
      body: JSON.stringify(projectForm),
    })
    Object.assign(projectForm, { name: '', description: '', status: 'active', due_date: '' })
    success.value = 'Project created.'
    await loadWorkspace()
  })
}

async function createTask() {
  if (!taskForm.title.trim()) return setError('Task title is required.')
  await mutate(async () => {
    await request('/api/v1/tasks', {
      method: 'POST',
      body: JSON.stringify({
        ...taskForm,
        project_id: taskForm.project_id || null,
      }),
    })
    Object.assign(taskForm, {
      title: '',
      description: '',
      project_id: '',
      status: 'todo',
      priority: 'medium',
      due_date: '',
    })
    success.value = 'Task created.'
    await loadWorkspace()
  })
}

async function updateTaskStatus(task, status) {
  await mutate(async () => {
    await request(`/api/v1/tasks/${task.id}`, {
      method: 'PUT',
      body: JSON.stringify({ ...task, status, due_date: inputDate(task.due_date) }),
    })
    await loadWorkspace()
  }, false)
}

async function deleteTask(task) {
  await mutate(async () => {
    await request(`/api/v1/tasks/${task.id}`, { method: 'DELETE' })
    success.value = 'Task deleted.'
    await loadWorkspace()
  })
}

async function saveProfile() {
  if (!profileForm.name.trim()) return setError('Name is required.')
  await mutate(async () => {
    const updated = await request('/api/v1/auth/profile', {
      method: 'PUT',
      body: JSON.stringify(profileForm),
    })
    user.value = updated
    localStorage.setItem('qtera_user', JSON.stringify(updated))
    success.value = 'Profile saved.'
  })
}

async function mutate(callback, showLoader = true) {
  clearMessages()
  if (showLoader) loading.value = true
  try {
    await callback()
  } catch (err) {
    error.value = err.message
  } finally {
    if (showLoader) loading.value = false
  }
}

function logout() {
  token.value = ''
  user.value = null
  projects.value = []
  tasks.value = []
  users.value = []
  localStorage.removeItem('qtera_token')
  localStorage.removeItem('qtera_user')
}

function hydrateProfile() {
  profileForm.name = user.value?.name || ''
  profileForm.job_title = user.value?.job_title || ''
  profileForm.bio = user.value?.bio || ''
}

function tasksByStatus(status) {
  return tasks.value
    .filter((task) => task.status === status)
    .sort((a, b) => (priorityRank[a.priority] ?? 9) - (priorityRank[b.priority] ?? 9))
}

function projectName(projectId) {
  return projects.value.find((project) => project.id === projectId)?.name || 'No project'
}

function formatDate(value) {
  if (!value) return 'No date'
  return new Intl.DateTimeFormat('en', { month: 'short', day: 'numeric', year: 'numeric' }).format(new Date(value))
}

function inputDate(value) {
  if (!value) return ''
  return String(value).slice(0, 10)
}

function isOverdue(item) {
  return item.due_date && item.status !== 'done' && new Date(item.due_date) < new Date()
}

function clearMessages(clearSuccess = true) {
  error.value = ''
  if (clearSuccess) success.value = ''
}

function setError(message) {
  error.value = message
}
</script>

<template>
  <main v-if="!isAuthenticated" class="auth-page">
    <section class="auth-visual" aria-label="Qtera Taskflow preview">
      <img src="./assets/hero.png" alt="" />
      <div class="auth-visual__overlay">
        <p>Qtera Taskflow</p>
        <h1>Project execution, tasks, and team visibility in one workspace.</h1>
      </div>
    </section>

    <section class="auth-panel">
      <div class="brand-row">
        <span class="brand-mark">Q</span>
        <div>
          <strong>Qtera Taskflow</strong>
          <small>Neon-ready full-stack workspace</small>
        </div>
      </div>

      <div class="mode-switch" role="tablist">
        <button :class="{ active: authMode === 'login' }" @click="authMode = 'login'">Login</button>
        <button :class="{ active: authMode === 'register' }" @click="authMode = 'register'">Register</button>
      </div>

      <form class="auth-form" @submit.prevent="authenticate">
        <label v-if="authMode === 'register'">
          Name
          <input v-model="authForm.name" autocomplete="name" placeholder="Your name" />
        </label>
        <label>
          Email
          <input v-model="authForm.email" autocomplete="email" placeholder="admin@nexus.com" />
        </label>
        <label>
          Password
          <input v-model="authForm.password" autocomplete="current-password" type="password" placeholder="Minimum 8 chars" />
        </label>

        <p v-if="error" class="message error">{{ error }}</p>
        <p v-if="success" class="message success">{{ success }}</p>

        <button class="primary-button" :disabled="loading">
          {{ loading ? 'Please wait...' : authMode === 'login' ? 'Enter workspace' : 'Create account' }}
        </button>
      </form>
    </section>
  </main>

  <main v-else class="app-shell">
    <aside class="sidebar">
      <div class="brand-row">
        <span class="brand-mark">Q</span>
        <div>
          <strong>Qtera</strong>
          <small>Taskflow</small>
        </div>
      </div>

      <nav class="nav-list" aria-label="Main navigation">
        <button
          v-for="item in navItems"
          :key="item.id"
          :class="{ active: activeView === item.id }"
          @click="activeView = item.id"
        >
          <span class="nav-icon" :data-icon="item.icon"></span>
          {{ item.label }}
        </button>
      </nav>

      <div class="sidebar-user">
        <div class="avatar">{{ user.name?.slice(0, 1) }}</div>
        <div>
          <strong>{{ user.name }}</strong>
          <small>{{ user.role }}</small>
        </div>
      </div>
    </aside>

    <section class="workspace">
      <header class="topbar">
        <div>
          <p class="eyebrow">Workspace</p>
          <h1>{{ navItems.find((item) => item.id === activeView)?.label }}</h1>
        </div>
        <div class="topbar-actions">
          <button class="icon-button" title="Refresh workspace" @click="loadWorkspace">R</button>
          <button class="ghost-button" @click="logout">Sign out</button>
        </div>
      </header>

      <p v-if="error" class="message error">{{ error }}</p>
      <p v-if="success" class="message success">{{ success }}</p>

      <section v-if="activeView === 'dashboard'" class="view-stack">
        <div class="metric-grid">
          <article class="metric">
            <small>Active projects</small>
            <strong>{{ activeProjects }}</strong>
          </article>
          <article class="metric">
            <small>Total tasks</small>
            <strong>{{ stats.tasks }}</strong>
          </article>
          <article class="metric">
            <small>Done</small>
            <strong>{{ completionRate }}%</strong>
          </article>
          <article class="metric urgent">
            <small>Overdue</small>
            <strong>{{ overdueTasks || stats.overdue }}</strong>
          </article>
        </div>

        <div class="split-grid">
          <section class="panel">
            <div class="panel-heading">
              <h2>Execution board</h2>
              <button class="text-button" @click="activeView = 'tasks'">Open tasks</button>
            </div>
            <div class="mini-board">
              <div v-for="column in taskColumns" :key="column.id" class="mini-column">
                <span>{{ column.label }}</span>
                <strong>{{ tasksByStatus(column.id).length }}</strong>
              </div>
            </div>
          </section>

          <section class="panel">
            <div class="panel-heading">
              <h2>Recent projects</h2>
              <button class="text-button" @click="activeView = 'projects'">Manage</button>
            </div>
            <div class="list">
              <article v-for="project in projects.slice(0, 5)" :key="project.id" class="list-row">
                <div>
                  <strong>{{ project.name }}</strong>
                  <small>{{ project.description || 'No description' }}</small>
                </div>
                <span class="badge" :data-variant="project.status">{{ project.status }}</span>
              </article>
              <p v-if="!projects.length" class="empty-text">No projects yet.</p>
            </div>
          </section>
        </div>
      </section>

      <section v-if="activeView === 'projects'" class="view-stack">
        <section class="form-panel">
          <h2>Create project</h2>
          <div class="form-grid">
            <label>
              Project name
              <input v-model="projectForm.name" placeholder="Mobile rollout" />
            </label>
            <label>
              Status
              <select v-model="projectForm.status">
                <option value="planning">Planning</option>
                <option value="active">Active</option>
                <option value="paused">Paused</option>
                <option value="done">Done</option>
              </select>
            </label>
            <label>
              Due date
              <input v-model="projectForm.due_date" type="date" />
            </label>
            <label class="wide">
              Description
              <textarea v-model="projectForm.description" placeholder="Scope, goals, and constraints"></textarea>
            </label>
          </div>
          <button class="primary-button compact" :disabled="loading" @click="createProject">Create project</button>
        </section>

        <section class="project-grid">
          <article v-for="project in projects" :key="project.id" class="project-card">
            <div class="card-head">
              <span class="badge" :data-variant="project.status">{{ project.status }}</span>
              <small>{{ formatDate(project.due_date) }}</small>
            </div>
            <h3>{{ project.name }}</h3>
            <p>{{ project.description || 'No description' }}</p>
            <footer>
              <span>{{ tasks.filter((task) => task.project_id === project.id).length }} tasks</span>
              <span>{{ project.owner_id === user.id ? 'Owner' : 'Member' }}</span>
            </footer>
          </article>
        </section>
      </section>

      <section v-if="activeView === 'tasks'" class="view-stack">
        <section class="form-panel">
          <h2>Create task</h2>
          <div class="form-grid">
            <label>
              Title
              <input v-model="taskForm.title" placeholder="Prepare launch checklist" />
            </label>
            <label>
              Project
              <select v-model="taskForm.project_id">
                <option value="">No project</option>
                <option v-for="project in projects" :key="project.id" :value="project.id">{{ project.name }}</option>
              </select>
            </label>
            <label>
              Priority
              <select v-model="taskForm.priority">
                <option value="low">Low</option>
                <option value="medium">Medium</option>
                <option value="high">High</option>
                <option value="urgent">Urgent</option>
              </select>
            </label>
            <label>
              Status
              <select v-model="taskForm.status">
                <option value="todo">To do</option>
                <option value="in_progress">In progress</option>
                <option value="review">Review</option>
                <option value="done">Done</option>
              </select>
            </label>
            <label>
              Due date
              <input v-model="taskForm.due_date" type="date" />
            </label>
            <label class="wide">
              Description
              <textarea v-model="taskForm.description" placeholder="What needs to happen?"></textarea>
            </label>
          </div>
          <button class="primary-button compact" :disabled="loading" @click="createTask">Create task</button>
        </section>

        <section class="kanban">
          <div v-for="column in taskColumns" :key="column.id" class="kanban-column">
            <div class="column-title">
              <h2>{{ column.label }}</h2>
              <span>{{ tasksByStatus(column.id).length }}</span>
            </div>
            <article v-for="task in tasksByStatus(column.id)" :key="task.id" class="task-card">
              <div class="card-head">
                <span class="badge" :data-variant="task.priority">{{ task.priority }}</span>
                <button class="icon-button tiny" title="Delete task" @click="deleteTask(task)">X</button>
              </div>
              <h3>{{ task.title }}</h3>
              <p>{{ task.description || 'No description' }}</p>
              <small>{{ projectName(task.project_id) }} - {{ formatDate(task.due_date) }}</small>
              <select :value="task.status" @change="updateTaskStatus(task, $event.target.value)">
                <option value="todo">To do</option>
                <option value="in_progress">In progress</option>
                <option value="review">Review</option>
                <option value="done">Done</option>
              </select>
            </article>
          </div>
        </section>
      </section>

      <section v-if="activeView === 'team'" class="view-stack">
        <section class="panel">
          <div class="panel-heading">
            <h2>Team members</h2>
            <button class="text-button" @click="loadWorkspace">Refresh</button>
          </div>
          <div class="table">
            <div class="table-row table-head">
              <span>Name</span>
              <span>Email</span>
              <span>Role</span>
              <span>Joined</span>
            </div>
            <div v-for="member in users" :key="member.id" class="table-row">
              <span>{{ member.name }}</span>
              <span>{{ member.email }}</span>
              <span><span class="badge">{{ member.role }}</span></span>
              <span>{{ formatDate(member.created_at) }}</span>
            </div>
            <p v-if="user.role !== 'admin'" class="empty-text">Team list is available for admin accounts.</p>
          </div>
        </section>
      </section>

      <section v-if="activeView === 'profile'" class="view-stack narrow">
        <section class="form-panel">
          <h2>Profile</h2>
          <div class="profile-head">
            <div class="avatar large">{{ user.name?.slice(0, 1) }}</div>
            <div>
              <strong>{{ user.name }}</strong>
              <small>{{ user.email }}</small>
            </div>
          </div>
          <div class="form-grid single">
            <label>
              Name
              <input v-model="profileForm.name" />
            </label>
            <label>
              Job title
              <input v-model="profileForm.job_title" placeholder="Product Manager" />
            </label>
            <label>
              Bio
              <textarea v-model="profileForm.bio" placeholder="Short working bio"></textarea>
            </label>
          </div>
          <button class="primary-button compact" :disabled="loading" @click="saveProfile">Save profile</button>
        </section>
      </section>
    </section>
  </main>
</template>
