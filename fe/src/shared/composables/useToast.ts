import { useToastStore } from '@/shared/stores/toast.store'

export type ToastType = 'success' | 'error' | 'warning' | 'info'

export function useToast() {
  const store = useToastStore()
  return {
    success: (msg: string) => store.add('success', msg),
    error:   (msg: string) => store.add('error',   msg),
    warning: (msg: string) => store.add('warning', msg),
    info:    (msg: string) => store.add('info',    msg),
  }
}