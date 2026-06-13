<template>
  <div v-if="store.loading" class="space-y-4">
    <div class="h-8 w-64 bg-neutral-200 rounded animate-pulse" />
    <div class="nx-card p-6 h-40 animate-pulse bg-neutral-100" />
  </div>

  <div v-else-if="store.currentTask" class="space-y-6">
    <div class="flex items-start justify-between">
      <div>
        <h2 class="text-xl font-bold text-neutral-900">{{ store.currentTask.title }}</h2>
        <div class="flex items-center gap-2 mt-2">
          <NxBadge :status="store.currentTask.status" dot>{{ store.currentTask.status.replace('_', ' ') }}</NxBadge>
          <NxBadge :status="store.currentTask.priority">{{ store.currentTask.priority }}</NxBadge>
          <span v-if="store.currentTask.due_date" class="text-xs text-neutral-400">
            Due {{ formatDate(store.currentTask.due_date) }}
          </span>
        </div>
      </div>
      <NxButton variant="outline" size="sm" @click="router.back()">← Back</NxButton>
    </div>

    <div class="nx-card p-6">
      <h3 class="text-sm font-semibold text-neutral-700 mb-2">Description</h3>
      <p class="text-sm text-neutral-600 leading-relaxed">
        {{ store.currentTask.description || 'No description provided.' }}
      </p>
    </div>
  </div>

  <div v-else class="text-center py-16">
    <p class="text-4xl mb-3">✓</p>
    <p class="text-neutral-500 text-sm">Task not found</p>
    <NxButton variant="outline" size="sm" class="mt-4" @click="router.push('/tasks')">Back to tasks</NxButton>
  </div>
</template>

<script setup lang="ts">
import { onMounted }    from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useTaskStore } from '../store/task.store'
import { formatDate }   from '@/shared/utils/date.utils'
import NxBadge          from '@/shared/components/ui/NxBadge.vue'
import NxButton         from '@/shared/components/ui/NxButton.vue'

const route  = useRoute()
const router = useRouter()
const store  = useTaskStore()

onMounted(() => store.fetchTask(route.params.id as string))
</script>