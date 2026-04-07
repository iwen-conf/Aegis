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
        class: 'status-badge-completed',
        dotClass: 'bg-[var(--app-success)]',
      }
    case 'awaiting_human_review':
      return {
        label: formatStatusLabel(props.status),
        class: 'status-badge-awaiting',
        dotClass: 'bg-[var(--app-warning)]',
      }
    case 'failed':
      return {
        label: formatStatusLabel(props.status),
        class: 'status-badge-failed',
        dotClass: 'bg-[var(--app-danger)]',
      }
    default:
      return {
        label: formatStatusLabel(props.status),
        class: 'status-badge-pending',
        dotClass: 'bg-[var(--app-neutral)]',
      }
  }
})
</script>

<template>
  <span class="status-badge-custom" :class="appearance.class">
    <span class="status-dot" :class="appearance.dotClass" />
    {{ appearance.label }}
  </span>
</template>
