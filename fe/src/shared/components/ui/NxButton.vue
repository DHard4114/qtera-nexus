<template>
  <component
    :is="href ? 'a' : 'button'"
    :href="href"
    :type="href ? undefined : (type || 'button')"
    :disabled="disabled || loading"
    :class="classes"
    v-bind="$attrs"
  >
    <span
      v-if="loading"
      class="shrink-0 w-4 h-4 border-2 border-current border-t-transparent rounded-full animate-spin"
    />
    <slot name="icon-left" />
    <slot />
    <slot name="icon-right" />
  </component>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  variant?:  'solid' | 'ghost' | 'outline' | 'danger' | 'link'
  size?:     'sm' | 'md' | 'lg' | 'xl' | 'icon-sm' | 'icon-md'
  loading?:  boolean
  disabled?: boolean
  type?:     'button' | 'submit' | 'reset'
  href?:     string
  full?:     boolean
}>(), {
  variant: 'solid',
  size:    'md',
})

const variantMap: Record<string, string> = {
  solid:   'nx-btn-solid',
  ghost:   'nx-btn-ghost',
  outline: 'nx-btn-outline',
  danger:  'nx-btn-danger',
  link:    'underline text-brand-600 hover:text-brand-700 font-medium text-sm',
}

const sizeMap: Record<string, string> = {
  sm:        'nx-btn-sm',
  md:        'nx-btn-md',
  lg:        'nx-btn-lg',
  xl:        'nx-btn-xl',
  'icon-sm': 'nx-btn-icon-sm',
  'icon-md': 'nx-btn-icon-md',
}

const classes = computed(() => [
  props.variant !== 'link' ? 'nx-btn' : '',
  variantMap[props.variant] ?? variantMap.solid,
  sizeMap[props.size]       ?? sizeMap.md,
  props.full ? 'w-full' : '',
])
</script>