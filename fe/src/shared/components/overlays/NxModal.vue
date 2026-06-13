<template>
  <teleport to="body">
    <transition
      enter-active-class="transition-all duration-200 ease-out"
      enter-from-class="opacity-0"
      leave-active-class="transition-all duration-150 ease-in"
      leave-to-class="opacity-0"
    >
      <div
        v-if="modelValue"
        class="fixed inset-0 z-50 flex items-center justify-center p-4"
      >
        <div
          class="absolute inset-0 bg-black/40 backdrop-blur-[2px]"
          @click="!persistent && $emit('update:modelValue', false)"
        />
        <transition
          enter-active-class="transition-all duration-200 ease-out"
          enter-from-class="opacity-0 scale-95 translate-y-2"
          leave-active-class="transition-all duration-150 ease-in"
          leave-to-class="opacity-0 scale-95"
        >
          <div
            v-if="modelValue"
            class="relative bg-white rounded-2xl shadow-2xl flex flex-col overflow-hidden"
            :class="widthClass"
            :style="{ maxHeight: maxHeight }"
          >
            <div v-if="title || $slots.header" class="flex items-center justify-between px-6 py-4 border-b border-neutral-100 shrink-0">
              <slot name="header">
                <h2 class="text-base font-semibold text-neutral-900">{{ title }}</h2>
              </slot>
              <button
                v-if="!persistent"
                class="text-neutral-400 hover:text-neutral-600 transition-colors text-xl leading-none"
                @click="$emit('update:modelValue', false)"
              >×</button>
            </div>
            <div class="flex-1 overflow-y-auto px-6 py-5">
              <slot />
            </div>
            <div v-if="$slots.footer" class="px-6 py-4 border-t border-neutral-100 flex justify-end gap-3 shrink-0">
              <slot name="footer" />
            </div>
          </div>
        </transition>
      </div>
    </transition>
  </teleport>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  modelValue:  boolean
  title?:      string
  size?:       'sm' | 'md' | 'lg' | 'xl' | 'full'
  persistent?: boolean
  maxHeight?:  string
}>(), {
  size:      'md',
  maxHeight: '85vh',
})

defineEmits<{ 'update:modelValue': [value: boolean] }>()

const widthClass = computed(() => ({
  sm:   'w-full max-w-sm',
  md:   'w-full max-w-lg',
  lg:   'w-full max-w-2xl',
  xl:   'w-full max-w-4xl',
  full: 'w-full max-w-6xl',
}[props.size]))
</script>