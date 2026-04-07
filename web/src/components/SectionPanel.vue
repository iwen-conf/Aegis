<script setup lang="ts">
defineProps<{
  title: string
  description?: string
}>()
</script>

<template>
  <section class="section-panel animate-fade-in">
    <header class="section-panel-header">
      <div class="space-y-1 section-panel-copy">
        <div class="section-panel-title-group">
          <div class="section-panel-accent" />
          <h2 class="section-panel-title">
            {{ title }}
          </h2>
        </div>
        <p v-if="description" class="section-panel-desc">
          {{ description }}
        </p>
      </div>

      <div class="flex flex-wrap items-center gap-2">
        <slot name="actions" />
      </div>
    </header>

    <div class="section-panel-body">
      <slot />
    </div>
  </section>
</template>
