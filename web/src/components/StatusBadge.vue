<script setup lang="ts">
import { computed } from 'vue'

import { formatStatusLabel } from '@/lib/format'
import type { TaskStatus } from '@/types/aegis'

const props = defineProps<{
  status?: TaskStatus
}>()

const appearance = computed(() => {
  switch (props.status) {
    case 'completed':
      return {
        label: formatStatusLabel(props.status),
        type: 'success',
        className: 'border-transparent bg-[rgba(35,108,74,0.12)] text-[var(--app-success)]',
      }
    case 'awaiting_human_review':
      return {
        label: formatStatusLabel(props.status),
        type: 'warning',
        className: 'border-transparent bg-[rgba(178,108,24,0.14)] text-[var(--app-warning)]',
      }
    case 'failed':
      return {
        label: formatStatusLabel(props.status),
        type: 'danger',
        className: 'border-transparent bg-[rgba(195,79,57,0.12)] text-[var(--app-danger)]',
      }
    default:
      return {
        label: formatStatusLabel(props.status),
        type: 'info',
        className:
          'border-transparent bg-[rgba(24,32,36,0.08)] text-[var(--app-muted-strong)]',
      }
  }
})
</script>

<template>
  <el-tag
    round
    effect="light"
    :type="appearance.type as never"
    :class="['status-pill', appearance.className]"
  >
    {{ appearance.label }}
  </el-tag>
</template>
