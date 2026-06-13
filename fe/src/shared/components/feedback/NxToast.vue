<template>
  <teleport to="body">
    <div class="fixed bottom-4 right-4 z-[100] flex flex-col gap-2 pointer-events-none">
      <transition-group
        enter-active-class="transition-all duration-300 ease-out"
        enter-from-class="opacity-0 translate-y-4 scale-95"
        leave-active-class="transition-all duration-200 ease-in"
        leave-to-class="opacity-0 translate-x-8 scale-95"
      >
        <div
          v-for="toast in store.toasts"
          :key="toast.id"
          class="pointer-events-auto flex items-start gap-3 min-w-80 max-w-md px-4 py-3 rounded-xl shadow-lg text-sm font-medium"
          :class="colorMap[toast.type]"
        >
          <span class="shrink-0 mt-0.5 text-base">{{ iconMap[toast.type] }}</span>
          <span class="flex-1 leading-relaxed">{{ toast.message }}</span>
          <button
            class="shrink-0 opacity-60 hover:opacity-100 transition-opacity leading-none text-lg"
            @click="store.remove(toast.id)"
          >×</button>
        </div>
      </transition-group>
    </div>
  </teleport>
</template>

<script setup lang="ts">

import { useToastStore } from '@/shared/stores/toast.store'
import type { ToastType } from '@/shared/composables/useToast'

const store = useToastStore()

const colorMap: Record<ToastType, string> = {
  success: 'bg-green-600 text-white',
  error:   'bg-red-600 text-white',
  warning: 'bg-amber-500 text-white',
  info:    'bg-brand-600 text-white',
}

const iconMap: Record<ToastType, string> = {
  success: '✓', error: '✕', warning: '⚠', info: 'ℹ',
}
</script>