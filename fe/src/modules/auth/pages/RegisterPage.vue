<template>
  <div class="min-h-screen bg-neutral-950 flex items-center justify-center p-4">
    <div class="w-full max-w-sm">
      <div class="text-center mb-8">
        <div class="inline-flex w-12 h-12 rounded-2xl bg-brand-600 items-center justify-center text-white text-xl font-black mb-5">N</div>
        <h1 class="text-2xl font-bold text-white tracking-tight">Create Account</h1>
        <p class="text-neutral-500 text-sm mt-2">Join your workspace</p>
      </div>

      <div class="bg-neutral-900 border border-neutral-800 rounded-2xl p-7">
        <div v-if="error" class="mb-4 px-3 py-2.5 rounded-lg bg-red-500/10 border border-red-500/20 text-red-400 text-xs">
          {{ error }}
        </div>

        <form class="space-y-4" @submit.prevent="handleRegister">
          <NxInput v-model="form.name"     label="Full Name" placeholder="John Smith"         :error="errors.name"     required />
          <NxInput v-model="form.email"    label="Email"     type="email" placeholder="you@co.com" :error="errors.email"    required />
          <NxInput v-model="form.password" label="Password"  type="password" placeholder="Min 8 chars" :error="errors.password" required />
          <NxButton type="submit" :loading="loading" :full="true" size="lg" class="mt-1">
            Create account
          </NxButton>
        </form>

        <p class="text-center text-xs text-neutral-500 mt-5">
          Already have an account?
          <router-link to="/login" class="text-brand-400 hover:text-brand-300 transition-colors">Sign in</router-link>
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
const form    = reactive({ name: '', email: '', password: '' })
const errors  = reactive({ name: '', email: '', password: '' })

async function handleRegister() {
  errors.name = ''; errors.email = ''; errors.password = ''; error.value = ''
  if (!form.name.trim())          { errors.name     = 'Name is required';               return }
  if (!form.email)                { errors.email    = 'Email is required';              return }
  if (form.password.length < 8)   { errors.password = 'Password must be 8+ characters'; return }
  loading.value = true
  try {
    await auth.register(form)
    router.push('/dashboard')
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    error.value = err?.response?.data?.message ?? 'Registration failed'
  } finally {
    loading.value = false
  }
}
</script>