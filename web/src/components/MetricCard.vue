<script setup lang="ts">
import { ElCard } from 'element-plus'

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
    tone?: 'warm' | 'forest' | 'ink' | 'danger'
  }>(),
  {
    tone: 'ink',
  },
)

const toneClassMap: Record<NonNullable<typeof props.tone>, string> = {
  warm: 'from-[rgba(161,95,45,0.16)] to-[rgba(255,255,255,0.82)] text-[var(--app-primary-strong)]',
  forest: 'from-[rgba(41,107,75,0.16)] to-[rgba(255,255,255,0.82)] text-[var(--app-success)]',
  ink: 'from-[rgba(24,32,36,0.1)] to-[rgba(255,255,255,0.82)] text-[var(--app-ink)]',
  danger: 'from-[rgba(189,79,56,0.16)] to-[rgba(255,255,255,0.82)] text-[var(--app-danger)]',
}
</script>

<template>
  <ElCard class="surface-card relative overflow-hidden !border-none" shadow="never">
    <div
      class="absolute inset-x-0 top-0 h-px bg-gradient-to-r from-transparent via-white/90 to-transparent"
    />
    <div class="flex items-start justify-between gap-4">
      <div class="space-y-2">
        <p class="text-[11px] font-semibold uppercase tracking-[0.32em] text-[var(--app-muted)]">
          {{ eyebrow }}
        </p>
        <h3 class="text-sm font-semibold text-[var(--app-muted-strong)]">
          {{ title }}
        </h3>
        <p class="text-3xl font-semibold tracking-[-0.04em] text-[var(--app-ink)] md:text-4xl">
          {{ value }}
        </p>
        <p class="max-w-[24ch] text-sm leading-6 text-[var(--app-muted)]">
          {{ description }}
        </p>
      </div>

      <div
        class="flex h-12 w-12 items-center justify-center rounded-[10px] bg-gradient-to-br"
        :class="toneClassMap[props.tone]"
      >
        <AppIcon :name="props.iconName" class="h-6 w-6" />
      </div>
    </div>
  </ElCard>
</template>
