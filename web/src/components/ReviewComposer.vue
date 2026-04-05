<script setup lang="ts">
import { ref } from 'vue'
import {
  ElButton,
  ElForm,
  ElFormItem,
  ElIcon,
  ElInput,
  ElOption,
  ElRadioButton,
  ElRadioGroup,
  ElSelect,
  ElText,
  ElUpload,
} from 'element-plus'
import { UploadFilled } from '@element-plus/icons-vue'
import { notifyWarning } from '@/lib/notify'
import type {
  ContractType,
  CreateReviewSubmission,
} from '@/types/aegis'

const props = withDefaults(
  defineProps<{
    loading?: boolean
  }>(),
  {
    loading: false,
  },
)

const emit = defineEmits<{
  submit: [payload: CreateReviewSubmission]
}>()

const mode = ref<'text' | 'file'>('text')
const contractName = ref('')
const contractType = ref<ContractType>('software_development_agreement')
const content = ref('')
const selectedFile = ref<File | null>(null)
const MAX_REVIEW_UPLOAD_FILE_BYTES = 15 * 1024 * 1024
const MAX_REVIEW_UPLOAD_FILE_LABEL = '15 MB'
const contractTypeOptions = [
  { label: '软件开发合同', value: 'software_development_agreement' },
  { label: '保密协议', value: 'nda' },
  { label: '暂未分类', value: 'unknown' },
] satisfies Array<{ label: string; value: ContractType }>

function handleSubmit() {
  const currentFile = selectedFile.value

  if (!contractName.value.trim()) {
    notifyWarning('请先填写合同名称。')
    return
  }

  if (mode.value === 'text' && !content.value.trim()) {
    notifyWarning('请补充合同正文后再提交。')
    return
  }

  if (mode.value === 'text') {
    emit('submit', {
      mode: 'text',
      contract_name: contractName.value.trim(),
      contract_type: contractType.value,
      content: content.value.trim(),
    })
    return
  }

  if (!currentFile) {
    notifyWarning('请选择要提交的合同文件。')
    return
  }
  if (currentFile.size > MAX_REVIEW_UPLOAD_FILE_BYTES) {
    notifyWarning(`单个合同文件不能超过 ${MAX_REVIEW_UPLOAD_FILE_LABEL}，请压缩或拆分后再提交。`)
    return
  }

  emit('submit', {
    mode: 'file',
    contract_name: contractName.value.trim(),
    contract_type: contractType.value,
    file: currentFile as File,
  })
}

function reset() {
  mode.value = 'text'
  contractName.value = ''
  contractType.value = 'software_development_agreement'
  content.value = ''
  selectedFile.value = null
}

function handleFileSelection(file: { raw?: File }) {
  const nextFile = file.raw ?? null
  if (!nextFile) {
    selectedFile.value = null
    return
  }
  if (nextFile.size > MAX_REVIEW_UPLOAD_FILE_BYTES) {
    selectedFile.value = null
    notifyWarning(`单个合同文件不能超过 ${MAX_REVIEW_UPLOAD_FILE_LABEL}，请重新选择。`)
    return
  }

  selectedFile.value = nextFile
}

defineExpose({ reset })
</script>

<template>
  <div class="space-y-5">
    <div class="flex items-center gap-3">
      <ElRadioGroup v-model="mode" size="default">
        <ElRadioButton value="text">
          粘贴正文
        </ElRadioButton>
        <ElRadioButton value="file">
          上传文件
        </ElRadioButton>
      </ElRadioGroup>
    </div>

    <ElForm label-position="top">
      <div class="grid gap-4 md:grid-cols-2">
        <ElFormItem label="合同名称" data-testid="composer-contract-name-field">
          <ElInput
            v-model="contractName"
            data-testid="composer-contract-name"
            placeholder="例如：示例开发合同"
            :maxlength="80"
            show-word-limit
          />
        </ElFormItem>

        <ElFormItem label="合同类型" data-testid="composer-contract-type-field">
          <ElSelect
            v-model="contractType"
            data-testid="composer-contract-type"
            placeholder="请选择合同类型"
            class="w-full"
          >
            <ElOption
              v-for="option in contractTypeOptions"
              :key="option.value"
              :label="option.label"
              :value="option.value"
            />
          </ElSelect>
        </ElFormItem>
      </div>
    </ElForm>

    <div class="space-y-3">
      <template v-if="mode === 'text'">
        <div data-testid="composer-contract-content-field">
          <ElInput
            v-model="content"
            data-testid="composer-contract-content"
            type="textarea"
            :rows="6"
            resize="vertical"
            placeholder="粘贴需要审查的合同内容，系统会自动整理重点并给出下一步建议。"
          />
        </div>
      </template>

      <template v-else>
        <ElUpload
          drag
          action="#"
          :auto-upload="false"
          :show-file-list="false"
          :limit="1"
          accept=".txt,.docx,.pdf"
          :before-upload="() => false"
          :on-change="handleFileSelection"
        >
          <ElIcon class="mb-3 text-4xl text-[var(--app-primary-strong)]">
            <UploadFilled />
          </ElIcon>
          <div class="text-sm font-medium text-[var(--app-ink)]">
            拖拽文件到这里，或点击选择文件
          </div>
          <ElText size="small" class="mt-2 block !text-[var(--app-muted)]">
            支持 `.txt`、`.docx`、`.pdf`，单个文件最大 {{ MAX_REVIEW_UPLOAD_FILE_LABEL }}，建议上传可复制文字的版本。
          </ElText>
        </ElUpload>

        <div
          v-if="selectedFile"
          class="flex items-center justify-between gap-3 rounded-[var(--radius-md)] bg-[var(--app-surface)] border border-[var(--app-line)] px-4 py-3"
        >
          <div class="min-w-0">
            <p class="truncate text-sm font-semibold text-[var(--app-ink)]">
              {{ selectedFile.name }}
            </p>
            <p class="mt-1 text-xs text-[var(--app-muted)]">
              {{ Math.max(1, Math.round(selectedFile.size / 1024)) }} KB
            </p>
          </div>
          <ElButton link type="primary" @click="selectedFile = null">移除</ElButton>
        </div>
      </template>
    </div>

    <div class="flex items-center justify-between gap-4 rounded-[var(--radius-lg)] border border-[var(--app-line)] bg-[var(--app-surface)] px-4 py-3">
      <p class="text-sm text-[var(--app-muted)]">
        提交后生成摘要、风险和建议动作。
      </p>
      <ElButton type="primary" data-testid="composer-submit" :loading="props.loading" @click="handleSubmit">
        提交审查
      </ElButton>
    </div>
  </div>
</template>
