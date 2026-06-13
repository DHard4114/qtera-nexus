<template>
  <div
    class="rounded-full flex items-center justify-center font-bold text-white shrink-0 overflow-hidden"
    :class="[sizeClass, !src && bgClass]"
  >
    <img v-if="src" :src="src" :alt="name" class="w-full h-full object-cover" />
    <span v-else class="text-xs leading-none">{{ initials }}</span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  name?: string
  src?:  string
  size?: 'xs' | 'sm' | 'md' | 'lg'
}>(), { size: 'md', name: '?' })

const sizeClass: Record<string, string> = { xs: 'w-6 h-6', sm: 'w-7 h-7', md: 'w-8 h-8', lg: 'w-10 h-10' }
const bgColors = ['bg-brand-600','bg-purple-600','bg-green-600','bg-amber-600','bg-red-600','bg-cyan-600']

const initials = computed(() => {
  return (props.name || '?').split(' ').map(w => w[0]).join('').toUpperCase().slice(0, 2)
})

const bgClass = computed(() => {
  const idx = (props.name?.charCodeAt(0) ?? 0) % bgColors.length
  return bgColors[idx]
})
</script>