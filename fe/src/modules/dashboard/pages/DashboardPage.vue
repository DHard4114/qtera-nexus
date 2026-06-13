<template>
  <div class="space-y-6">
    <div>
      <h2 class="text-xl font-bold text-neutral-900">{{ greeting }}, {{ firstName }} 👋</h2>
      <p class="text-sm text-neutral-500 mt-0.5">Here's your workspace at a glance.</p>
    </div>

    <!-- Metric cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <div v-for="m in metrics" :key="m.label" class="nx-card p-5">
        <div class="flex items-center justify-between mb-3">
          <span class="text-xs font-semibold text-neutral-400 uppercase tracking-wider">{{ m.label }}</span>
          <span class="text-lg">{{ m.icon }}</span>
        </div>
        <p class="text-2xl font-bold text-neutral-900">{{ m.value }}</p>
      </div>
    </div>

    <!-- Content grid -->
    <div class="grid grid-cols-1 lg:grid-cols-3 gap-6">
      <!-- Recent Tasks -->
      <div class="lg:col-span-2 nx-card">
        <div class="px-5 py-4 border-b border-neutral-100 flex items-center justify-between">
          <h3 class="text-sm font-semibold text-neutral-800">Recent Tasks</h3>
          <router-link to="/tasks" class="text-xs text-brand-600 hover:underline">View all →</router-link>
        </div>
        <div v-if="taskStore.loading" class="p-5 space-y-3">
          <div v-for="i in 5" :key="i" class="h-10 bg-neutral-100 rounded-lg animate-pulse" />
        </div>
        <div v-else-if="!taskStore.tasks.length" class="py-12 text-center text-sm text-neutral-400">
          No tasks yet.
          <router-link to="/tasks" class="text-brand-600 underline ml-1">Create one</router-link>
        </div>
        <div v-else class="divide-y divide-neutral-100">
          <div
            v-for="task in taskStore.tasks.slice(0, 6)"
            :key="task.id"
            class="flex items-center gap-3 px-5 py-3"
          >
            <NxBadge :status="task.status" dot>{{ task.status.replace('_', ' ') }}</NxBadge>
            <span class="flex-1 text-sm text-neutral-700 truncate">{{ task.title }}</span>
            <NxBadge :status="task.priority">{{ task.priority }}</NxBadge>
          </div>
        </div>
      </div>

      <!-- Quick actions -->
      <div class="nx-card p-5">
        <h3 class="text-sm font-semibold text-neutral-800 mb-4">Quick Actions</h3>
        <div class="space-y-1">
          <router-link
            v-for="a in quickActions"
            :key="a.path"
            :to="a.path"
            class="flex items-center gap-3 px-3 py-2.5 rounded-lg hover:bg-neutral-100 transition-colors text-sm text-neutral-700"
          >
            <span class="text-base">{{ a.icon }}</span>
            {{ a.label }}
          </router-link>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from 'vue'
import { useAuthStore }    from '@/modules/auth/store/auth.store'
import { useProjectStore } from '@/modules/projects/store/project.store'
import { useTaskStore }    from '@/modules/tasks/store/task.store'
import NxBadge             from '@/shared/components/ui/NxBadge.vue'

const auth         = useAuthStore()
const projectStore = useProjectStore()
const taskStore    = useTaskStore()

const hour      = new Date().getHours()
const greeting  = computed(() => hour < 12 ? 'Good morning' : hour < 17 ? 'Good afternoon' : 'Good evening')
const firstName = computed(() => auth.user?.name?.split(' ')[0] ?? 'there')

const metrics = computed(() => [
  { label: 'Projects',    value: projectStore.total,                    icon: '◈' },
  { label: 'To Do',       value: taskStore.summary['todo']        ?? 0, icon: '○' },
  { label: 'In Progress', value: taskStore.summary['in_progress'] ?? 0, icon: '◑' },
  { label: 'Done',        value: taskStore.summary['done']        ?? 0, icon: '◉' },
])

const quickActions = [
  { path: '/projects', label: 'All Projects',       icon: '◈' },
  { path: '/tasks',    label: 'All Tasks',           icon: '✓' },
  { path: '/tasks?status=in_progress', label: 'In-Progress', icon: '◑' },
]

onMounted(() => {
  projectStore.fetchProjects({ limit: 100 })
  taskStore.fetchTasks({ limit: 6 })
  taskStore.fetchSummary()
})
</script>