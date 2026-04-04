<script setup lang="ts">
import { ElAlert } from 'element-plus'

const props = withDefaults(
  defineProps<{
    tone?: 'info' | 'warning' | 'error' | 'success'
    title: string
    description?: string
  }>(),
  {
    tone: 'info',
    description: '',
  },
)
</script>

<template>
  <ElAlert
    :type="props.tone"
    :title="props.title"
    :description="props.description || undefined"
    :closable="false"
    show-icon
  >
    <template v-if="$slots.default && !props.description" #default>
      <slot />
    </template>
  </ElAlert>
</template>
