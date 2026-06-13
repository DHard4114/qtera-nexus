import { defineStore } from 'pinia'
import { ref } from 'vue'
import type { ToastType } from '@/shared/composables/useToast'

interface Toast { id: number; type: ToastType; message: string }

export const useToastStore = defineStore('nx-toast', () => {
  const toasts = ref<Toast[]>([])

  function add(type: ToastType, message: string) {
    const id = Date.now() + Math.random()
    toasts.value.push({ id, type, message })
    setTimeout(() => remove(id), 4500)
  }

  function remove(id: number) {
    toasts.value = toasts.value.filter(t => t.id !== id)
  }

  return { toasts, add, remove }
})