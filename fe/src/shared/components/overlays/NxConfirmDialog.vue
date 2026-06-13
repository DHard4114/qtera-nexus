<template>
  <NxModal
    :model-value="modelValue"
    :title="title"
    size="sm"
    @update:model-value="$emit('update:modelValue', $event)"
  >
    <p class="text-sm text-neutral-600 leading-relaxed">{{ message }}</p>
    <template #footer>
      <NxButton variant="outline" size="md" @click="$emit('update:modelValue', false)">Cancel</NxButton>
      <NxButton variant="danger" size="md" :loading="loading" @click="$emit('confirm')">
        {{ confirmLabel }}
      </NxButton>
    </template>
  </NxModal>
</template>

<script setup lang="ts">
import NxModal  from './NxModal.vue'
import NxButton from '../ui/NxButton.vue'

withDefaults(defineProps<{
  modelValue:    boolean
  title:         string
  message:       string
  confirmLabel?: string
  loading?:      boolean
}>(), { confirmLabel: 'Delete' })

defineEmits<{
  'update:modelValue': [value: boolean]
  confirm: []
}>()
</script>