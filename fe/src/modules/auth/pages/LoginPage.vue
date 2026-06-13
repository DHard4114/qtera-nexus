<template>
  <div class="min-h-screen bg-neutral-950 flex items-center justify-center p-4">
    <div class="w-full max-w-sm">
      <div class="text-center mb-8">
        <div class="inline-flex w-12 h-12 rounded-2xl bg-brand-600 items-center justify-center text-white text-xl font-black mb-5">N</div>
        <h1 class="text-2xl font-bold text-white tracking-tight">Qtera Nexus</h1>
        <p class="text-neutral-500 text-sm mt-2">Sign in to your workspace</p>
      </div>

      <div class="bg-neutral-900 border border-neutral-800 rounded-2xl p-7">
        <div v-if="error" class="mb-4 px-3 py-2.5 rounded-lg bg-red-500/10 border border-red-500/20 text-red-400 text-xs">
          {{ error }}
        </div>

        <form class="space-y-4" @submit.prevent="handleLogin">
          <NxInput
            v-model="form.email"
            label="Email"
            type="email"
            placeholder="you@company.com"
            :error="errors.email"
            required
          />
          <NxInput
            v-model="form.password"
            label="Password"
            type="password"
            placeholder="••••••••"
            :error="errors.password"
            required
          />
          <NxButton type="submit" :loading="loading" :full="true" size="lg" class="mt-1">
            Sign in
          </NxButton>
        </form>

        <p class="text-center text-xs text-neutral-500 mt-5">
          No account?
          <router-link to="/register" class="text-brand-400 hover:text-brand-300 transition-colors">
            Create one
          </router-link>
        </p>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter }     from 'vue-router'
import { useAuthStore }  from '../store/auth.store'
import NxInput           from '@/shared/components/ui/NxInput.vue'
import NxButton          from '@/shared/components/ui/NxButton.vue'

const router  = useRouter()
const auth    = useAuthStore()
const loading = ref(false)
const error   = ref('')
const form    = reactive({ email: '', password: '' })
const errors  = reactive({ email: '', password: '' })

async function handleLogin() {
  errors.email = ''; errors.password = ''; error.value = ''
  if (!form.email)    { errors.email    = 'Email is required';    return }
  if (!form.password) { errors.password = 'Password is required'; return }
  loading.value = true
  try {
    await auth.login(form)
    router.push('/dashboard')
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    error.value = err?.response?.data?.message ?? 'Invalid credentials'
  } finally {
    loading.value = false
  }
}
</script>