<template>
  <div class="min-h-screen flex items-center justify-center p-4">
    <div class="text-center">
      <p class="text-8xl font-black text-neutral-200 select-none">404</p>
      <h1 class="text-2xl font-bold text-neutral-800 mt-4">Page not found</h1>
      <p class="text-neutral-500 text-sm mt-2 mb-8">The page you're looking for doesn't exist.</p>
      <NxButton @click="router.push('/')">Go home</NxButton>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import NxButton from '@/shared/components/ui/NxButton.vue'
const router = useRouter()
</script>