<template>
  <div class="w-full">
    <div class="overflow-x-auto">
      <table class="w-full text-sm">
        <thead>
          <tr class="border-b border-neutral-200">
            <th
              v-for="col in columns"
              :key="col.key"
              class="px-4 py-3 text-left font-medium text-neutral-500 whitespace-nowrap tracking-wide text-xs uppercase"
              :class="col.sortable && 'cursor-pointer select-none hover:text-neutral-700'"
              @click="col.sortable && $emit('sort', col.key)"
            >
              {{ col.label }}
              <span v-if="col.sortable" class="ml-1 text-neutral-300">↕</span>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="loading" v-for="i in 5" :key="i">
            <td v-for="col in columns" :key="col.key" class="px-4 py-3">
              <div class="h-4 bg-neutral-100 rounded animate-pulse" :class="i % 2 ? 'w-full' : 'w-3/4'" />
            </td>
          </tr>

          <tr v-else-if="!rows?.length">
            <td :colspan="columns.length">
              <slot name="empty">
                <div class="py-16 text-center">
                  <p class="text-4xl mb-3">{{ emptyIcon }}</p>
                  <p class="font-medium text-neutral-600 text-sm">{{ emptyTitle }}</p>
                  <p class="text-neutral-400 text-xs mt-1">{{ emptyDescription }}</p>
                </div>
              </slot>
            </td>
          </tr>

          <tr
            v-else
            v-for="row in rows"
            :key="String(row.id)"
            class="border-b border-neutral-100 last:border-0 hover:bg-neutral-50/70 transition-colors"
            :class="rowClickable && 'cursor-pointer'"
            @click="rowClickable && $emit('row-click', row)"
          >
            <td v-for="col in columns" :key="col.key" class="px-4 py-3">
              <slot :name="col.key" :row="row" :value="row[col.key]">
                <span class="text-neutral-700">{{ row[col.key] ?? '—' }}</span>
              </slot>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<script setup lang="ts">
interface Column {
  key:          string
  label:        string
  sortable?:    boolean
  width?:       string
}

withDefaults(defineProps<{
  columns:           Column[]
  rows?:             Record<string, unknown>[]
  loading?:          boolean
  rowClickable?:     boolean
  emptyIcon?:        string
  emptyTitle?:       string
  emptyDescription?: string
}>(), {
  emptyIcon:        '📭',
  emptyTitle:       'No results',
  emptyDescription: 'Nothing to show here yet.',
})

defineEmits<{
  'row-click': [row: Record<string, unknown>]
  'sort':      [key: string]
}>()
</script>