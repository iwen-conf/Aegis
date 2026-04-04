<script setup lang="ts">
import { ElEmpty } from 'element-plus'

defineProps<{
  description: string
}>()
</script>

<template>
  <ElEmpty :description="description" :image-size="96" />
</template>
