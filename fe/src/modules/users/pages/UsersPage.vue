<template>
  <div class="space-y-5">
    <div>
      <h2 class="text-xl font-bold text-neutral-900">User Management</h2>
      <p class="text-sm text-neutral-500 mt-0.5">Admin view of all platform users.</p>
    </div>

    <div class="nx-card">
      <NxDataTable
        :columns="columns"
        :rows="(users as unknown as Record<string, unknown>[])"
        :loading="loading"
        empty-icon="○"
        empty-title="No users found"
        empty-description="Users appear here after registration."
      >
        <template #role="{ value }">
          <NxBadge :status="String(value)">{{ value }}</NxBadge>
        </template>
        <template #is_active="{ value }">
          <NxBadge :variant="value ? 'success' : 'neutral'">{{ value ? 'Active' : 'Inactive' }}</NxBadge>
        </template>
        <template #created_at="{ value }">
          <span class="text-xs text-neutral-400">{{ formatDate(String(value)) }}</span>
        </template>
      </NxDataTable>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted }  from 'vue'
import { apiClient }       from '@/shared/api/client'
import { formatDate }      from '@/shared/utils/date.utils'
import NxDataTable         from '@/shared/components/tables/NxDataTable.vue'
import NxBadge             from '@/shared/components/ui/NxBadge.vue'

const columns = [
  { key: 'name',       label: 'Name' },
  { key: 'email',      label: 'Email' },
  { key: 'role',       label: 'Role' },
  { key: 'is_active',  label: 'Status' },
  { key: 'created_at', label: 'Joined' },
]

const users   = ref<Record<string, unknown>[]>([])
const loading = ref(false)

onMounted(async () => {
  loading.value = true
  try {
    const res = await apiClient.get<{ data: Record<string, unknown>[] }>('/api/v1/users')
    users.value = res.data.data ?? []
  } finally { loading.value = false }
})
</script>