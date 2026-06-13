<template>
  <div> <div class="space-y-5">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-xl font-bold text-neutral-900">Tasks</h2>
          <p class="text-sm text-neutral-500 mt-0.5">{{ store.total }} total</p>
        </div>
        <NxButton @click="openCreate">+ New Task</NxButton>
      </div>

      <div class="nx-card p-3 flex flex-wrap gap-3">
        <NxInput v-model="filters.search" placeholder="Search tasks…" class="w-64">
          <template #icon-left>🔍</template>
        </NxInput>
        <select v-model="filters.status" class="nx-input w-36">
          <option value="">All Status</option>
          <option v-for="s in STATUSES"    :key="s.value" :value="s.value">{{ s.label }}</option>
        </select>
        <select v-model="filters.priority" class="nx-input w-32">
          <option value="">All Priority</option>
          <option v-for="p in PRIORITIES" :key="p.value" :value="p.value">{{ p.label }}</option>
        </select>
      </div>

      <div class="nx-card">
        <NxDataTable
          :columns="columns"
          :rows="(store.tasks as unknown as Record<string, unknown>[])"
          :loading="store.loading"
          empty-icon="✓"
          empty-title="No tasks yet"
          empty-description="Create your first task to get started."
        >
          <template #status="{ value }">
            <NxBadge :status="String(value)" dot>{{ String(value).replace('_', ' ') }}</NxBadge>
          </template>
          <template #priority="{ value }">
            <NxBadge :status="String(value)">{{ value }}</NxBadge>
          </template>
          <template #due_date="{ value }">
            <span class="text-xs text-neutral-400">{{ value ? formatShortDate(String(value)) : '—' }}</span>
          </template>
          <template #actions="{ row }">
            <div class="flex gap-1.5" @click.stop>
              <NxButton variant="ghost" size="sm" @click="openEdit(row as unknown as Task)">Edit</NxButton>
              <NxButton variant="ghost" size="sm" @click="openDelete(row as unknown as Task)">Delete</NxButton>
            </div>
          </template>
        </NxDataTable>
        <div class="px-5 py-3 border-t border-neutral-100">
          <NxPagination
            :current-page="page"
            :total-pages="totalPages"
            :total="store.total"
            :limit="limit"
            @change="goTo"
          />
        </div>
      </div>
    </div>

    <NxModal v-model="modal.isOpen.value" :title="editTarget ? 'Edit Task' : 'New Task'">
      <div class="space-y-4">
        <NxInput v-model="form.title" label="Title *" placeholder="What needs to be done?" :error="formErrors.title" />
        <div>
          <label class="block text-sm font-medium text-neutral-700 mb-1.5">Description</label>
          <textarea v-model="form.description" rows="3" class="nx-input resize-none" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-sm font-medium text-neutral-700 mb-1.5">Status</label>
            <select v-model="form.status" class="nx-input">
              <option v-for="s in STATUSES" :key="s.value" :value="s.value">{{ s.label }}</option>
            </select>
          </div>
          <div>
            <label class="block text-sm font-medium text-neutral-700 mb-1.5">Priority</label>
            <select v-model="form.priority" class="nx-input">
              <option v-for="p in PRIORITIES" :key="p.value" :value="p.value">{{ p.label }}</option>
            </select>
          </div>
        </div>
        <NxInput v-model="form.due_date" label="Due Date" type="date" />
      </div>
      <template #footer>
        <NxButton variant="outline" @click="closeModal">Cancel</NxButton>
        <NxButton :loading="submitting" @click="handleSubmit">
          {{ editTarget ? 'Update' : 'Create' }}
        </NxButton>
      </template>
    </NxModal>

    <NxConfirmDialog
      v-model="deleteDialog.isOpen.value"
      title="Delete Task"
      :message="`Delete '${deleteTarget?.title}'?`"
      :loading="deleting"
      @confirm="handleDelete"
    />

  </div>
</template>

<script setup lang="ts">
import { reactive, ref, watch, onMounted } from 'vue'
import { useTaskStore }    from '../store/task.store'
import type { Task }       from '../types/task.types'
import { usePagination }   from '@/shared/composables/usePagination'
import { useDebounce }     from '@/shared/composables/useDebounce'
import { useModal }        from '@/shared/composables/useModal'
import { useToast }        from '@/shared/composables/useToast'
import { formatShortDate } from '@/shared/utils/date.utils'
import { toInputDate }     from '@/shared/utils/date.utils'
import NxButton            from '@/shared/components/ui/NxButton.vue'
import NxInput             from '@/shared/components/ui/NxInput.vue'
import NxBadge             from '@/shared/components/ui/NxBadge.vue'
import NxDataTable         from '@/shared/components/tables/NxDataTable.vue'
import NxPagination        from '@/shared/components/tables/NxPagination.vue'
import NxModal             from '@/shared/components/overlays/NxModal.vue'
import NxConfirmDialog     from '@/shared/components/overlays/NxConfirmDialog.vue'

const STATUSES   = [
  { value: 'todo',        label: 'To Do' },
  { value: 'in_progress', label: 'In Progress' },
  { value: 'review',      label: 'Review' },
  { value: 'done',        label: 'Done' },
]
const PRIORITIES = [
  { value: 'low',    label: 'Low' },
  { value: 'medium', label: 'Medium' },
  { value: 'high',   label: 'High' },
]

const columns = [
  { key: 'title',    label: 'Task',     sortable: true },
  { key: 'status',   label: 'Status' },
  { key: 'priority', label: 'Priority' },
  { key: 'due_date', label: 'Due' },
  { key: 'actions',  label: '' },
]

const store       = useTaskStore()
const toast       = useToast()
const modal       = useModal()
const deleteDialog = useModal()
const { page, limit, total, totalPages, goTo } = usePagination(20)

const filters      = reactive({ search: '', status: '', priority: '' })
const dSearch      = useDebounce(ref(filters.search))
const editTarget   = ref<Task | null>(null)
const deleteTarget = ref<Task | null>(null)
const submitting   = ref(false)
const deleting     = ref(false)
const form         = reactive({ title: '', description: '', status: 'todo', priority: 'medium', due_date: '' })
const formErrors   = reactive({ title: '' })

function load() {
  store.fetchTasks({
    search: dSearch.value, status: filters.status, priority: filters.priority,
    page: page.value, limit: limit.value,
  })
  total.value = store.total
}

watch([() => dSearch.value, () => filters.status, () => filters.priority, page], load)
onMounted(() => { load(); store.fetchSummary() })

function openCreate() {
  editTarget.value = null
  Object.assign(form, { title: '', description: '', status: 'todo', priority: 'medium', due_date: '' })
  formErrors.title = ''
  modal.open()
}

function openEdit(t: Task) {
  editTarget.value = t
  Object.assign(form, {
    title: t.title, description: t.description, status: t.status, priority: t.priority,
    due_date: toInputDate(t.due_date),
  })
  formErrors.title = ''
  modal.open()
}

function openDelete(t: Task) { deleteTarget.value = t; deleteDialog.open() }
function closeModal()        { modal.close(); editTarget.value = null }

async function handleSubmit() {
  formErrors.title = ''
  if (!form.title.trim()) { formErrors.title = 'Title is required'; return }
  submitting.value = true
  try {
    if (editTarget.value) {
      await store.updateTask(editTarget.value.id, { ...form })
      toast.success('Task updated')
    } else {
      await store.createTask({ ...form })
      toast.success('Task created')
    }
    closeModal(); load()
  } catch { toast.error('Failed to save task') }
  finally { submitting.value = false }
}

async function handleDelete() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await store.deleteTask(deleteTarget.value.id)
    toast.success('Task deleted')
    deleteDialog.close(); load()
  } catch { toast.error('Failed to delete') }
  finally { deleting.value = false }
}
</script>