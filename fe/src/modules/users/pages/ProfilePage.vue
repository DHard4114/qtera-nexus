<template>
  <div class="max-w-lg space-y-6">
    <div>
      <h2 class="text-xl font-bold text-neutral-900">Profile</h2>
      <p class="text-sm text-neutral-500 mt-0.5">Manage your account details.</p>
    </div>

    <div class="nx-card p-6 space-y-5">
      <!-- Avatar placeholder -->
      <div class="flex items-center gap-4">
        <NxAvatar :name="auth.user?.name" size="lg" />
        <div>
          <p class="font-semibold text-neutral-900">{{ auth.user?.name }}</p>
          <NxBadge :status="auth.user?.role ?? 'member'">{{ auth.user?.role }}</NxBadge>
        </div>
      </div>

      <div class="border-t border-neutral-100 pt-5 space-y-4">
        <NxInput v-model="form.name"      label="Full Name"  :error="errors.name" />
        <NxInput v-model="form.job_title" label="Job Title" />
        <div>
          <label class="block text-sm font-medium text-neutral-700 mb-1.5">Bio</label>
          <textarea v-model="form.bio" rows="3" class="nx-input resize-none" placeholder="Tell us a bit about yourself…" />
        </div>
        <NxButton :loading="saving" @click="handleSave">Save changes</NxButton>
      </div>
    </div>

    <!-- Change password -->
    <div class="nx-card p-6 space-y-4">
      <h3 class="text-sm font-semibold text-neutral-800">Change Password</h3>
      <NxInput v-model="pwd.current" label="Current password" type="password" :error="pwdErrors.current" />
      <NxInput v-model="pwd.new_"    label="New password"     type="password" :error="pwdErrors.new_" hint="Minimum 8 characters" />
      <NxButton variant="outline" :loading="changingPwd" @click="handleChangePwd">Update password</NxButton>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref, onMounted } from 'vue'
import { useAuthStore } from '@/modules/auth/store/auth.store'
import { apiClient }    from '@/shared/api/client'
import { useToast }     from '@/shared/composables/useToast'
import NxInput          from '@/shared/components/ui/NxInput.vue'
import NxButton         from '@/shared/components/ui/NxButton.vue'
import NxBadge          from '@/shared/components/ui/NxBadge.vue'
import NxAvatar         from '@/shared/components/ui/NxAvatar.vue'

const auth  = useAuthStore()
const toast = useToast()

const form   = reactive({ name: '', job_title: '', bio: '' })
const errors = reactive({ name: '' })
const saving = ref(false)

const pwd      = reactive({ current: '', new_: '' })
const pwdErrors = reactive({ current: '', new_: '' })
const changingPwd = ref(false)

onMounted(() => {
  form.name      = auth.user?.name      ?? ''
  form.job_title = auth.user?.job_title ?? ''
  form.bio       = auth.user?.bio       ?? ''
})

async function handleSave() {
  errors.name = ''
  if (!form.name.trim()) { errors.name = 'Name is required'; return }
  saving.value = true
  try {
    await apiClient.put('/api/v1/auth/profile', form)
    await auth.fetchMe()
    toast.success('Profile updated')
  } catch { toast.error('Failed to update profile') }
  finally { saving.value = false }
}

async function handleChangePwd() {
  pwdErrors.current = ''; pwdErrors.new_ = ''
  if (!pwd.current)        { pwdErrors.current = 'Current password required'; return }
  if (pwd.new_.length < 8) { pwdErrors.new_    = 'Min 8 characters';          return }
  changingPwd.value = true
  try {
    await apiClient.post('/api/v1/auth/change-password', {
      current_password: pwd.current,
      new_password:     pwd.new_,
    })
    toast.success('Password changed')
    pwd.current = ''; pwd.new_ = ''
  } catch (e: unknown) {
    const err = e as { response?: { data?: { message?: string } } }
    toast.error(err?.response?.data?.message ?? 'Failed to change password')
  } finally { changingPwd.value = false }
}
</script>