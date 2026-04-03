<script setup lang="ts">
defineProps<{
  title: string
  description: string
}>()
</script>

<template>
  <section class="surface-card p-5 md:p-6">
    <header
      class="mb-5 flex flex-col gap-4 border-b border-[var(--app-line)] pb-4 md:flex-row md:items-end md:justify-between"
    >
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

    <slot />
  </section>
</template>
