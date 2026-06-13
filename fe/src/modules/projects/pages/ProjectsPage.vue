<template>
  <div> <div class="space-y-5">
      <div class="flex items-center justify-between">
        <div>
          <h2 class="text-xl font-bold text-neutral-900">Projects</h2>
          <p class="text-sm text-neutral-500 mt-0.5">{{ store.total }} total</p>
        </div>
        <NxButton @click="openCreate">+ New Project</NxButton>
      </div>

      <div class="nx-card p-3 flex flex-wrap gap-3">
        <NxInput v-model="filters.search" placeholder="Search projects…" class="w-64">
          <template #icon-left>🔍</template>
        </NxInput>
        <select v-model="filters.status" class="nx-input w-40">
          <option value="">All Status</option>
          <option v-for="s in STATUSES" :key="s.value" :value="s.value">{{ s.label }}</option>
        </select>
      </div>

      <div class="nx-card">
        <NxDataTable
          :columns="columns"
          :rows="(store.projects as unknown as Record<string, unknown>[])"
          :loading="store.loading"
          empty-icon="◈"
          empty-title="No projects yet"
          empty-description="Create your first project to start organising tasks."
          row-clickable
          @row-click="r => router.push(`/projects/${r.id}`)"
        >
          <template #color="{ value }">
            <span class="inline-block w-3 h-3 rounded-full" :style="{ background: String(value) }" />
          </template>
          <template #status="{ value }">
            <NxBadge :status="String(value)">{{ String(value).replace('_', ' ') }}</NxBadge>
          </template>
          <template #task_count="{ value }">
            <span class="text-neutral-500 text-xs">{{ value }} tasks</span>
          </template>
          <template #created_at="{ value }">
            <span class="text-neutral-400 text-xs">{{ formatDate(String(value)) }}</span>
          </template>
          <template #actions="{ row }">
            <div class="flex gap-1.5" @click.stop>
              <NxButton variant="ghost" size="sm" @click="openEdit(row as unknown as Project)">Edit</NxButton>
              <NxButton variant="ghost" size="sm" @click="openDelete(row as unknown as Project)">Delete</NxButton>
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

    <NxModal v-model="modal.isOpen.value" :title="editTarget ? 'Edit Project' : 'New Project'">
      <div class="space-y-4">
        <NxInput v-model="form.title"       label="Title *"       placeholder="Project name"        :error="formErrors.title" />
        <div>
          <label class="block text-sm font-medium text-neutral-700 mb-1.5">Description</label>
          <textarea v-model="form.description" rows="3" class="nx-input resize-none" placeholder="What is this project about?" />
        </div>
        <div class="grid grid-cols-2 gap-3">
          <div>
            <label class="block text-sm font-medium text-neutral-700 mb-1.5">Status</label>
            <select v-model="form.status" class="nx-input">
              <option v-for="s in STATUSES" :key="s.value" :value="s.value">{{ s.label }}</option>
            </select>
          </div>
          <NxInput v-model="form.color" label="Accent colour" type="color" />
        </div>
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
      title="Delete Project"
      :message="`Delete '${deleteTarget?.title}'? All associated tasks will be unlinked.`"
      :loading="deleting"
      @confirm="handleDelete"
    />

  </div>
</template>

<script setup lang="ts">
import { reactive, ref, watch, onMounted } from 'vue'
import { useRouter }         from 'vue-router'
import { useProjectStore }   from '../store/project.store'
import type { Project }      from '../types/project.types'
import { usePagination }     from '@/shared/composables/usePagination'
import { useDebounce }       from '@/shared/composables/useDebounce'
import { useModal }          from '@/shared/composables/useModal'
import { useToast }          from '@/shared/composables/useToast'
import { formatDate }        from '@/shared/utils/date.utils'
import NxButton              from '@/shared/components/ui/NxButton.vue'
import NxInput               from '@/shared/components/ui/NxInput.vue'
import NxBadge               from '@/shared/components/ui/NxBadge.vue'
import NxDataTable           from '@/shared/components/tables/NxDataTable.vue'
import NxPagination          from '@/shared/components/tables/NxPagination.vue'
import NxModal               from '@/shared/components/overlays/NxModal.vue'
import NxConfirmDialog       from '@/shared/components/overlays/NxConfirmDialog.vue'

const STATUSES = [
  { value: 'active',    label: 'Active' },
  { value: 'on_hold',   label: 'On Hold' },
  { value: 'completed', label: 'Completed' },
  { value: 'archived',  label: 'Archived' },
]

const columns = [
  { key: 'color',      label: '' },
  { key: 'title',      label: 'Project',  sortable: true },
  { key: 'status',     label: 'Status' },
  { key: 'task_count', label: 'Tasks' },
  { key: 'created_at', label: 'Created',  sortable: true },
  { key: 'actions',    label: '' },
]

const router        = useRouter()
const store         = useProjectStore()
const toast         = useToast()
const modal         = useModal()
const deleteDialog  = useModal()
const { page, limit, total, totalPages, goTo } = usePagination(20)

const filters       = reactive({ search: '', status: '' })
const dSearch       = useDebounce(ref(filters.search))
const editTarget    = ref<Project | null>(null)
const deleteTarget  = ref<Project | null>(null)
const submitting    = ref(false)
const deleting      = ref(false)
const form          = reactive({ title: '', description: '', status: 'active', color: '#3d62f5' })
const formErrors    = reactive({ title: '' })

function load() {
  store.fetchProjects({
    search: dSearch.value, status: filters.status,
    page: page.value, limit: limit.value,
  })
  total.value = store.total
}

watch([() => dSearch.value, () => filters.status, page], load)
onMounted(load)

// Fungsi sisanya tetap aman seperti bawaan kodinganmu...
function openCreate() {
  editTarget.value = null
  Object.assign(form, { title: '', description: '', status: 'active', color: '#3d62f5' })
  formErrors.title = ''
  modal.open()
}

function openEdit(p: Project) {
  editTarget.value = p
  Object.assign(form, { title: p.title, description: p.description, status: p.status, color: p.color })
  formErrors.title = ''
  modal.open()
}

function openDelete(p: Project) { deleteTarget.value = p; deleteDialog.open() }
function closeModal() { modal.close(); editTarget.value = null }

async function handleSubmit() {
  formErrors.title = ''
  if (!form.title.trim()) { formErrors.title = 'Title is required'; return }
  submitting.value = true
  try {
    if (editTarget.value) {
      await store.updateProject(editTarget.value.id, { ...form })
      toast.success('Project updated')
    } else {
      await store.createProject({ ...form })
      toast.success('Project created')
    }
    closeModal()
    load()
  } catch { toast.error('Failed to save project') }
  finally { submitting.value = false }
}

async function handleDelete() {
  if (!deleteTarget.value) return
  deleting.value = true
  try {
    await store.deleteProject(deleteTarget.value.id)
    toast.success('Project deleted')
    deleteDialog.close()
    load()
  } catch { toast.error('Failed to delete') }
  finally { deleting.value = false }
}
</script>