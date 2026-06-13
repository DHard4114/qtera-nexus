<template>
  <div class="flex h-screen overflow-hidden bg-neutral-50">
    <NxSidebar :collapsed="uiStore.sidebarCollapsed" />
    <div class="flex flex-col flex-1 min-w-0 overflow-hidden">
      <!-- Topbar -->
      <header class="h-14 shrink-0 bg-white border-b border-neutral-200 flex items-center justify-between px-6">
        <h1 class="text-sm font-semibold text-neutral-800">{{ pageTitle }}</h1>
        <div class="flex items-center gap-2">
          <span class="text-xs text-neutral-400">{{ auth.user?.name }}</span>
          <NxButton variant="ghost" size="icon-sm" title="Sign out" @click="handleLogout">
            ⏻
          </NxButton>
        </div>
      </header>

      <!-- Main -->
      <main class="flex-1 overflow-y-auto">
        <div class="max-w-screen-xl mx-auto px-6 py-6">
          <router-view v-slot="{ Component }">
            <transition name="page" mode="out-in">
              <component :is="Component" :key="route.path" />
            </transition>
          </router-view>
        </div>
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed }      from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useUiStore }    from '@/shared/stores/ui.store'
import { useAuthStore }  from '@/modules/auth/store/auth.store'
import NxSidebar from '@/shared/components/layout/NxSidebar.vue'
import NxButton  from '@/shared/components/ui/NxButton.vue'

const route   = useRoute()
const router  = useRouter()
const uiStore = useUiStore()
const auth    = useAuthStore()

const TITLE_MAP: Record<string, string> = {
  '/dashboard': 'Dashboard',
  '/projects':  'Projects',
  '/tasks':     'Tasks',
  '/profile':   'Profile',
  '/settings':  'Settings',
  '/users':     'User Management',
}

const pageTitle = computed(() =>
  TITLE_MAP[route.path] ??
  route.path.split('/').filter(Boolean).pop()?.replace(/-/g, ' ') ?? 'Page'
)

function handleLogout() {
  auth.logout()
  router.push('/login')
}
</script>

<style scoped>
.page-enter-active, .page-leave-active { transition: opacity 0.15s, transform 0.15s; }
.page-enter-from  { opacity: 0; transform: translateY(6px); }
.page-leave-to    { opacity: 0; transform: translateY(-6px); }
</style>