<template>
  <router-link
    :to="path"
    class="flex items-center gap-3 px-2 py-2 rounded-lg text-sm transition-all duration-150 overflow-hidden"
    :class="isActive
      ? 'bg-brand-600/90 text-white font-medium'
      : 'text-neutral-400 hover:text-neutral-200 hover:bg-neutral-800/60'"
  >
    <span class="shrink-0 w-5 h-5 flex items-center justify-center text-base leading-none">{{ icon }}</span>
    <transition
      enter-active-class="fade-slide-enter-active"
      enter-from-class="fade-slide-enter-from"
      leave-active-class="fade-slide-leave-active"
      leave-to-class="fade-slide-leave-to"
    >
      <span v-if="!collapsed" class="whitespace-nowrap text-sm">{{ label }}</span>
    </transition>
  </router-link>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'

const props = defineProps<{
  path:      string
  label:     string
  icon:      string
  collapsed: boolean
}>()

const route    = useRoute()
const isActive = computed(() =>
  route.path === props.path || route.path.startsWith(props.path + '/')
)
</script>

<style scoped>
.fade-slide-enter-active,
.fade-slide-leave-active { transition: opacity 0.15s, transform 0.15s; }
.fade-slide-enter-from,
.fade-slide-leave-to     { opacity: 0; transform: translateX(-4px); }
</style>