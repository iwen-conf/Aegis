<script setup lang="ts">
import { ElOption, ElSelect } from 'element-plus'

interface SelectOption {
  label: string
  value: string
}

const props = withDefaults(
  defineProps<{
    modelValue?: string
    options: readonly SelectOption[]
    placeholder?: string
    clearable?: boolean
    disabled?: boolean
  }>(),
  {
    modelValue: '',
    placeholder: '请选择',
    clearable: false,
    disabled: false,
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: string | undefined]
}>()

function handleChange(value: string | undefined) {
  emit('update:modelValue', value === '' ? undefined : value)
}
</script>

<template>
  <ElSelect
    :model-value="props.modelValue"
    :placeholder="props.placeholder"
    :clearable="props.clearable"
    :disabled="props.disabled"
    @update:model-value="handleChange"
  >
    <ElOption
      v-for="option in props.options"
      :key="option.value"
      :label="option.label"
      :value="option.value"
    />
  </ElSelect>
</template>
