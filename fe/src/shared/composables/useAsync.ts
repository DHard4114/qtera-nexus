import { ref, type Ref } from 'vue'

export function useAsync<T>(fn: (...args: unknown[]) => Promise<T>) {
  const data    = ref<T | null>(null) as Ref<T | null>
  const loading = ref(false)
  const error   = ref<string | null>(null)

  async function execute(...args: unknown[]): Promise<T | null> {
    loading.value = true
    error.value   = null
    try {
      const result = await fn(...args)
      data.value   = result
      return result
    } catch (e: unknown) {
      const err = e as { response?: { data?: { message?: string } } }
      error.value = err?.response?.data?.message ?? 'Something went wrong'
      return null
    } finally {
      loading.value = false
    }
  }

  function reset() { data.value = null; loading.value = false; error.value = null }

  return { data, loading, error, execute, reset }
}