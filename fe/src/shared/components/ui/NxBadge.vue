<template>
  <span
    class="inline-flex items-center gap-1 px-2 py-0.5 rounded-full text-xs font-medium whitespace-nowrap"
    :class="colorClass"
  >
    <span v-if="dot" class="w-1.5 h-1.5 rounded-full bg-current opacity-80" />
    <slot />
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const STATUS_COLORS: Record<string, string> = {
  // Project statuses
  active:      'bg-green-100 text-green-700',
  on_hold:     'bg-amber-100 text-amber-700',
  completed:   'bg-blue-100  text-blue-700',
  archived:    'bg-neutral-100 text-neutral-500',
  // Task statuses
  todo:        'bg-neutral-100 text-neutral-600',
  in_progress: 'bg-blue-100  text-blue-700',
  review:      'bg-purple-100 text-purple-700',
  done:        'bg-green-100 text-green-700',
  // Priority
  low:         'bg-neutral-100 text-neutral-500',
  medium:      'bg-amber-100 text-amber-700',
  high:        'bg-red-100   text-red-600',
  // Roles
  admin:       'bg-brand-100 text-brand-700',
  member:      'bg-neutral-100 text-neutral-600',
}

const VARIANT_COLORS: Record<string, string> = {
  success: 'bg-green-100 text-green-700',
  warning: 'bg-amber-100 text-amber-700',
  error:   'bg-red-100   text-red-600',
  info:    'bg-brand-100 text-brand-700',
  neutral: 'bg-neutral-100 text-neutral-600',
}

const props = defineProps<{
  status?:  string
  variant?: 'success' | 'warning' | 'error' | 'info' | 'neutral'
  dot?:     boolean
}>()

const colorClass = computed(() => {
  if (props.status) return STATUS_COLORS[props.status] ?? 'bg-neutral-100 text-neutral-600'
  return VARIANT_COLORS[props.variant ?? 'neutral']
})
</script>