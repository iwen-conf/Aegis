<script setup lang="ts">
import AppIcon from './AppIcon.vue'

const props = withDefaults(
  defineProps<{
    eyebrow: string
    title: string
    value: string | number
    description: string
    iconName:
      | 'data-line'
      | 'warn-triangle'
      | 'finished'
      | 'reading'
    tone?: 'primary' | 'success' | 'warning' | 'danger'
  }>(),
  {
    tone: 'primary',
  },
)

const toneIconBg: Record<NonNullable<typeof props.tone>, string> = {
  primary: 'bg-[var(--app-primary-soft)] text-[var(--app-primary-strong)]',
  success: 'bg-[var(--app-success-soft)] text-[var(--app-success)]',
  warning: 'bg-[var(--app-warning-soft)] text-[var(--app-warning)]',
  danger: 'bg-[var(--app-danger-soft)] text-[var(--app-danger)]',
}

const toneEyebrow: Record<NonNullable<typeof props.tone>, string> = {
  primary: 'text-[var(--app-primary-strong)]',
  success: 'text-[var(--app-success)]',
  warning: 'text-[var(--app-warning)]',
  danger: 'text-[var(--app-danger)]',
}
</script>

<template>
  <div class="metric-card glass-card-glow">
    <div class="flex items-start justify-between gap-4">
      <div class="space-y-3">
        <p
          class="metric-card-eyebrow"
          :class="toneEyebrow[props.tone]"
        >
          {{ eyebrow }}
        </p>
        <p class="metric-card-value">
          {{ value }}
        </p>
        <h3 class="text-sm font-medium text-[var(--app-muted-strong)]">
          {{ title }}
        </h3>
      </div>

      <div
        class="metric-card-icon"
        :class="toneIconBg[props.tone]"
      >
        <AppIcon :name="props.iconName" class="h-5 w-5" />
      </div>
    </div>
    <p class="mt-3 text-xs leading-5 text-[var(--app-muted)]">
      {{ description }}
    </p>
  </div>
</template>
