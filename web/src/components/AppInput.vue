<script setup lang="ts">
import { computed } from 'vue'
import { ElInput } from 'element-plus'

const props = withDefaults(
  defineProps<{
    modelValue?: string
    type?: 'text' | 'password' | 'search'
    placeholder?: string
    maxlength?: number
    showWordLimit?: boolean
    clearable?: boolean
    disabled?: boolean
  }>(),
  {
    modelValue: '',
    type: 'text',
    placeholder: '',
    maxlength: undefined,
    showWordLimit: false,
    clearable: false,
    disabled: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string]
  keyup: [event: KeyboardEvent]
}>()

const inputType = computed(() => (props.type === 'search' ? 'text' : props.type))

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
    :type="inputType"
      :placeholder="props.placeholder"
      :maxlength="props.maxlength"
    :show-word-limit="props.showWordLimit"
    :clearable="props.clearable"
    :disabled="props.disabled"
    @update:model-value="handleInput"
    @keyup="handleKeyup"
  >
    <template v-if="$slots.prefix" #prefix>
      <slot name="prefix" />
    </template>
  </ElInput>
</template>
