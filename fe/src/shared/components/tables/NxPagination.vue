<template>
  <div v-if="totalPages > 1" class="flex items-center justify-between pt-4">
    <p class="text-xs text-neutral-500">
      Showing {{ start }}–{{ end }} of <strong>{{ total }}</strong>
    </p>
    <div class="flex items-center gap-1">
      <NxButton variant="outline" size="sm" :disabled="currentPage <= 1" @click="$emit('change', currentPage - 1)">←</NxButton>
      <template v-for="p in visiblePages" :key="p">
        <span v-if="p === '...'" class="px-2 text-neutral-400 text-sm">…</span>
        <NxButton
          v-else
          :variant="p === currentPage ? 'solid' : 'outline'"
          size="sm"
          @click="$emit('change', p as number)"
        >{{ p }}</NxButton>
      </template>
      <NxButton variant="outline" size="sm" :disabled="currentPage >= totalPages" @click="$emit('change', currentPage + 1)">→</NxButton>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import NxButton from '../ui/NxButton.vue'

const props = defineProps<{
  currentPage: number
  totalPages:  number
  total:       number
  limit:       number
}>()

defineEmits<{ change: [page: number] }>()

const start = computed(() => (props.currentPage - 1) * props.limit + 1)
const end   = computed(() => Math.min(props.currentPage * props.limit, props.total))

const visiblePages = computed(() => {
  const pages: (number | string)[] = []
  const total = props.totalPages
  const cur   = props.currentPage
  if (total <= 7) {
    for (let i = 1; i <= total; i++) pages.push(i)
    return pages
  }
  pages.push(1)
  if (cur > 3) pages.push('...')
  for (let i = Math.max(2, cur - 1); i <= Math.min(total - 1, cur + 1); i++) pages.push(i)
  if (cur < total - 2) pages.push('...')
  pages.push(total)
  return pages
})
</script>