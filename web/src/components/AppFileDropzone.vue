<script setup lang="ts">
import { ElIcon, ElUpload } from 'element-plus'
import { UploadFilled } from '@element-plus/icons-vue'
import type { UploadFile, UploadFiles } from 'element-plus'

import AppButton from './AppButton.vue'

const props = withDefaults(
  defineProps<{
    modelValue?: File | null
    accept?: string
    title?: string
    helperText?: string
  }>(),
  {
    modelValue: null,
    accept: '',
    title: '拖拽文件到这里，或点击选择文件',
    helperText: '',
  },
)

const emit = defineEmits<{
  'update:modelValue': [value: File | null]
}>()

function updateFile(file: File | null) {
  emit('update:modelValue', file)
}

function handleFileSelection(file: UploadFile, _files: UploadFiles) {
  updateFile((file.raw as File | undefined) ?? null)
}

function handleExceed(files: File[]) {
  updateFile(files[0] ?? null)
}
</script>

<template>
  <div class="space-y-4">
    <ElUpload
      class="w-full"
      drag
      action="#"
      :auto-upload="false"
      :show-file-list="false"
      :limit="1"
      :accept="props.accept"
      :on-change="handleFileSelection"
      :on-exceed="handleExceed"
      :before-upload="() => false"
    >
      <ElIcon class="mb-3 text-4xl text-[var(--app-primary-strong)]">
        <UploadFilled />
      </ElIcon>
      <div class="text-sm font-medium text-[var(--app-ink)]">
        {{ props.title }}
      </div>
      <p v-if="props.helperText" class="mt-2 text-xs text-[var(--app-muted)]">
        {{ props.helperText }}
      </p>
    </ElUpload>

    <div
      v-if="props.modelValue"
      class="flex items-center justify-between gap-3 rounded-[10px] bg-[var(--app-subtle)] px-4 py-3"
    >
      <div class="min-w-0">
        <p class="truncate text-sm font-semibold text-[var(--app-ink)]">
          {{ props.modelValue.name }}
        </p>
        <p class="mt-1 text-xs text-[var(--app-muted)]">
          {{ Math.max(1, Math.round(props.modelValue.size / 1024)) }} KB
        </p>
      </div>
      <AppButton variant="link" @click="updateFile(null)">移除</AppButton>
    </div>
  </div>
</template>
