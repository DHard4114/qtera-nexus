<template>
  <div class="flex flex-col gap-1.5">
    <label v-if="label" :for="inputId" class="text-sm font-medium text-neutral-700">
      {{ label }}
      <span v-if="required" class="text-red-500 ml-0.5">*</span>
    </label>
    <div class="relative">
      <div v-if="$slots['icon-left']" class="absolute left-3 top-1/2 -translate-y-1/2 text-neutral-400 pointer-events-none">
        <slot name="icon-left" />
      </div>
      <input
        :id="inputId"
        :type="type"
        :value="modelValue"
        :placeholder="placeholder"
        :disabled="disabled"
        :required="required"
        :class="[
          'nx-input',
          hasError      && 'nx-input-error',
          $slots['icon-left']  && 'pl-9',
          $slots['icon-right'] && 'pr-9',
        ]"
        @input="$emit('update:modelValue', ($event.target as HTMLInputElement).value)"
        @blur="$emit('blur', $event)"
      />
      <div v-if="$slots['icon-right']" class="absolute right-3 top-1/2 -translate-y-1/2 text-neutral-400 pointer-events-none">
        <slot name="icon-right" />
      </div>
    </div>
    <p v-if="hasError" class="text-xs text-red-500">{{ error }}</p>
    <p v-else-if="hint" class="text-xs text-neutral-500">{{ hint }}</p>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(defineProps<{
  modelValue?:  string | number
  label?:       string
  placeholder?: string
  type?:        string
  id?:          string
  error?:       string
  hint?:        string
  disabled?:    boolean
  required?:    boolean
}>(), { type: 'text' })

defineEmits<{
  'update:modelValue': [value: string]
  'blur': [event: FocusEvent]
}>()

const inputId  = computed(() => props.id || `nx-input-${Math.random().toString(36).slice(2)}`)
const hasError = computed(() => !!props.error)
</script>