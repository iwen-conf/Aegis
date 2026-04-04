<script setup lang="ts">
import { ElInput } from 'element-plus'

const props = withDefaults(
  defineProps<{
    modelValue?: string
    placeholder?: string
    rows?: number
    disabled?: boolean
  }>(),
  {
    modelValue: '',
    placeholder: '',
    rows: 5,
    disabled: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  keyup: [event: KeyboardEvent]
}>()

function handleInput(value: string | number | null | undefined) {
  emit('update:modelValue', String(value ?? ''))
}

function handleKeyup(event: KeyboardEvent) {
  emit('keyup', event)
}
</script>

<template>
  <ElInput
    :model-value="props.modelValue"
    type="textarea"
    :placeholder="props.placeholder"
    :rows="props.rows"
    :disabled="props.disabled"
    resize="vertical"
    @update:model-value="handleInput"
    @keyup="handleKeyup"
  />
</template>
