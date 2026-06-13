<template>
  <div v-if="store.loading" class="space-y-4">
    <div class="h-8 w-48 bg-neutral-200 rounded animate-pulse" />
    <div class="nx-card p-6 h-40 animate-pulse bg-neutral-100" />
  </div>

  <div v-else-if="store.currentProject" class="space-y-6">
    <!-- Header -->
    <div class="flex items-start justify-between">
      <div class="flex items-center gap-3">
        <span
          class="w-4 h-4 rounded-full shrink-0"
          :style="{ background: store.currentProject.color }"
        />
        <div>
          <h2 class="text-xl font-bold text-neutral-900">{{ store.currentProject.title }}</h2>
          <div class="flex items-center gap-2 mt-1">
            <NxBadge :status="store.currentProject.status">{{ store.currentProject.status.replace('_', ' ') }}</NxBadge>
            <span class="text-xs text-neutral-400">{{ store.currentProject.task_count }} tasks</span>
          </div>
        </div>
      </div>
      <NxButton variant="outline" size="sm" @click="router.back()">← Back</NxButton>
    </div>

    <!-- Description -->
    <div class="nx-card p-6">
      <h3 class="text-sm font-semibold text-neutral-700 mb-2">Description</h3>
      <p class="text-sm text-neutral-600 leading-relaxed">
        {{ store.currentProject.description || 'No description provided.' }}
      </p>
    </div>

    <!-- Meta -->
    <div class="nx-card p-6 grid grid-cols-2 gap-4">
      <div>
        <p class="text-xs text-neutral-400 mb-1">Created</p>
        <p class="text-sm font-medium text-neutral-700">{{ formatDate(store.currentProject.created_at) }}</p>
      </div>
      <div>
        <p class="text-xs text-neutral-400 mb-1">Last updated</p>
        <p class="text-sm font-medium text-neutral-700">{{ formatDate(store.currentProject.updated_at) }}</p>
      </div>
    </div>
  </div>

  <div v-else class="text-center py-16">
    <p class="text-4xl mb-3">◈</p>
    <p class="text-neutral-500 text-sm">Project not found</p>
    <NxButton variant="outline" size="sm" class="mt-4" @click="router.push('/projects')">Back to projects</NxButton>
  </div>
</template>

<script setup lang="ts">
import { onMounted }       from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useProjectStore } from '../store/project.store'
import { formatDate }      from '@/shared/utils/date.utils'
import NxBadge             from '@/shared/components/ui/NxBadge.vue'
import NxButton            from '@/shared/components/ui/NxButton.vue'

const route  = useRoute()
const router = useRouter()
const store  = useProjectStore()

onMounted(() => store.fetchProject(route.params.id as string))
</script>