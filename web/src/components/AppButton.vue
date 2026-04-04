<script setup lang="ts">
import { computed } from 'vue'
import { ElButton } from 'element-plus'

const props = withDefaults(
  defineProps<{
    variant?: 'primary' | 'secondary' | 'warning' | 'link'
    loading?: boolean
    disabled?: boolean
    type?: 'button' | 'submit' | 'reset'
  }>(),
  {
    variant: 'secondary',
    loading: false,
    disabled: false,
    type: 'button',
  },
)

const buttonType = computed(() => {
  switch (props.variant) {
    case 'primary':
      return 'primary'
    case 'warning':
      return 'warning'
    default:
      return 'default'
  }
})

const isPlain = computed(() => props.variant === 'secondary')
const isLink = computed(() => props.variant === 'link')
</script>

<template>
  <ElButton
    class="app-button"
    :type="buttonType"
    :plain="isPlain"
    :link="isLink"
    :loading="props.loading"
    :disabled="props.disabled || props.loading"
    :native-type="props.type"
  >
    <slot />
  </ElButton>
</template>
