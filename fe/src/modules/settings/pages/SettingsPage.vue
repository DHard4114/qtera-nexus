<template>
  <div class="max-w-lg space-y-6">
    <div>
      <h2 class="text-xl font-bold text-neutral-900">Settings</h2>
      <p class="text-sm text-neutral-500 mt-0.5">Workspace preferences.</p>
    </div>

    <div class="nx-card p-6 space-y-5">
      <h3 class="text-sm font-semibold text-neutral-800">Appearance</h3>
      <div class="flex items-center justify-between">
        <div>
          <p class="text-sm font-medium text-neutral-700">Collapsed sidebar</p>
          <p class="text-xs text-neutral-400">Save horizontal space</p>
        </div>
        <button
          class="relative w-10 h-5 rounded-full transition-colors"
          :class="uiStore.sidebarCollapsed ? 'bg-brand-600' : 'bg-neutral-200'"
          @click="uiStore.toggleSidebar()"
        >
          <span
            class="absolute top-0.5 w-4 h-4 rounded-full bg-white shadow transition-transform"
            :class="uiStore.sidebarCollapsed ? 'translate-x-5' : 'translate-x-0.5'"
          />
        </button>
      </div>
    </div>

    <div class="nx-card p-6">
      <h3 class="text-sm font-semibold text-neutral-800 mb-4">Danger Zone</h3>
      <NxButton variant="danger" size="md" @click="handleLogout">Sign out</NxButton>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter }    from 'vue-router'
import { useAuthStore } from '@/modules/auth/store/auth.store'
import { useUiStore }   from '@/shared/stores/ui.store'
import NxButton         from '@/shared/components/ui/NxButton.vue'

const router    = useRouter()
const auth      = useAuthStore()
const uiStore   = useUiStore()

function handleLogout() { auth.logout(); router.push('/login') }
</script>