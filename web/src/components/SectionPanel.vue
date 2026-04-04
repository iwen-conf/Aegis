<script setup lang="ts">
import { ElCard } from 'element-plus'

defineProps<{
  title: string
  description: string
}>()
</script>

<template>
  <ElCard class="surface-card !border-none" shadow="never">
    <template #header>
      <header class="flex flex-col gap-4 md:flex-row md:items-end md:justify-between">
        <div class="space-y-2">
          <h2 class="text-xl font-semibold tracking-[-0.03em] text-[var(--app-ink)]">
            {{ title }}
          </h2>
          <p class="max-w-[60ch] text-sm leading-6 text-[var(--app-muted)]">
            {{ description }}
          </p>
        </div>

        <div class="flex flex-wrap items-center gap-2">
          <slot name="actions" />
        </div>
      </header>
    </template>

    <slot />
  </ElCard>
</template>
