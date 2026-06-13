<template>
  <aside
    :class="[
      'flex flex-col h-full bg-neutral-950 text-white transition-all duration-300 ease-out shrink-0',
      collapsed ? 'w-16' : 'w-60',
    ]"
  >
    <!-- Logo -->
    <div class="flex items-center px-4 h-14 border-b border-neutral-800 shrink-0 overflow-hidden">
      <div class="flex items-center gap-3">
        <div class="shrink-0 w-7 h-7 rounded-lg bg-brand-600 flex items-center justify-center text-white text-xs font-black">N</div>
        <transition name="fade-slide">
          <span v-if="!collapsed" class="font-bold text-sm tracking-tight whitespace-nowrap">Qtera Nexus</span>
        </transition>
      </div>
    </div>

    <!-- Navigation -->
    <nav class="flex-1 py-3 px-2 space-y-0.5 overflow-y-auto">
      <NxNavItem
        v-for="item in navItems"
        :key="item.path"
        :icon="item.icon"
        :label="item.label"
        :path="item.path"
        :collapsed="collapsed"
      />
      <template v-if="isAdmin">
        <div v-if="!collapsed" class="px-2 pt-4 pb-1 text-[10px] font-semibold uppercase tracking-wider text-neutral-600">Admin</div>
        <NxNavItem icon="◎" label="Users" path="/users" :collapsed="collapsed" />
      </template>
    </nav>

    <!-- User -->
    <div class="px-2 py-3 border-t border-neutral-800 shrink-0">
      <div class="flex items-center gap-3 px-2 py-2 rounded-lg hover:bg-neutral-800/60 cursor-pointer transition-colors overflow-hidden">
        <NxAvatar :name="auth.user?.name" size="sm" />
        <transition name="fade-slide">
          <div v-if="!collapsed" class="flex-1 min-w-0">
            <p class="text-xs font-medium text-white truncate">{{ auth.user?.name }}</p>
            <p class="text-[11px] text-neutral-500 truncate">{{ auth.user?.role }}</p>
          </div>
        </transition>
      </div>
      <button
        class="mt-1 w-full flex items-center justify-center p-1.5 rounded-lg text-neutral-600 hover:text-neutral-300 hover:bg-neutral-800/60 transition-colors text-xs"
        @click="uiStore.toggleSidebar()"
      >
        {{ collapsed ? '→' : '←' }}
      </button>
    </div>
  </aside>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import { useAuthStore } from '@/modules/auth/store/auth.store'
import { useUiStore }   from '@/shared/stores/ui.store'
import NxNavItem from './NxNavItem.vue'
import NxAvatar  from '@/shared/components/ui/NxAvatar.vue'

defineProps<{ collapsed: boolean }>()

const auth    = useAuthStore()
const uiStore = useUiStore()
const isAdmin = computed(() => auth.user?.role === 'admin')

const navItems = [
  { path: '/dashboard', label: 'Dashboard', icon: '▦' },
  { path: '/projects',  label: 'Projects',  icon: '◈' },
  { path: '/tasks',     label: 'Tasks',     icon: '✓' },
  { path: '/profile',   label: 'Profile',   icon: '○' },
  { path: '/settings',  label: 'Settings',  icon: '⊙' },
]
</script>

<style scoped>
.fade-slide-enter-active,
.fade-slide-leave-active { transition: opacity 0.15s, transform 0.15s; }
.fade-slide-enter-from,
.fade-slide-leave-to     { opacity: 0; transform: translateX(-4px); }
</style>