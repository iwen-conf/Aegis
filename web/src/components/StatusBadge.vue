<script setup lang="ts">
import { computed } from 'vue'
import { ElTag } from 'element-plus'

import { formatStatusLabel } from '@/lib/format'
import type { TaskStatus } from '@/types/aegis'

type TagTone = 'success' | 'warning' | 'danger' | 'info'
type TagEffect = 'light' | 'plain'

const props = defineProps<{
  status?: TaskStatus
}>()

const appearance = computed(() => {
  switch (props.status) {
    case 'completed':
      return {
        label: formatStatusLabel(props.status),
        type: 'success' as TagTone,
        effect: 'light' as TagEffect,
      }
    case 'awaiting_human_review':
      return {
        label: formatStatusLabel(props.status),
        type: 'warning' as TagTone,
        effect: 'light' as TagEffect,
      }
    case 'failed':
      return {
        label: formatStatusLabel(props.status),
        type: 'danger' as TagTone,
        effect: 'light' as TagEffect,
      }
    default:
      return {
        label: formatStatusLabel(props.status),
        type: 'info' as TagTone,
        effect: 'plain' as TagEffect,
      }
  }
})
</script>

<template>
  <ElTag class="status-pill status-badge" :type="appearance.type" :effect="appearance.effect">
    {{ appearance.label }}
  </ElTag>
</template>
