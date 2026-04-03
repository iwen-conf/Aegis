<script setup lang="ts">
import { UploadFilled } from '@element-plus/icons-vue'
import { ref } from 'vue'
import { ElMessage } from 'element-plus'
import type { UploadFile, UploadFiles } from 'element-plus'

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
const uploadList = ref<UploadFile[]>([])
const selectedFile = ref<File | null>(null)

function handleFileChange(file: UploadFile, nextFiles: UploadFiles) {
  uploadList.value = nextFiles.slice(-1)
  selectedFile.value = file.raw ?? null
}

function handleFileRemove() {
  uploadList.value = []
  selectedFile.value = null
}

function handleSubmit() {
  if (!contractName.value.trim()) {
    ElMessage.warning('请先填写合同名称。')
    return
  }

  if (mode.value === 'text' && !content.value.trim()) {
    ElMessage.warning('请补充合同正文后再提交。')
    return
  }

  if (mode.value === 'file' && !selectedFile.value) {
    ElMessage.warning('请选择要提交的合同文件。')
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

  emit('submit', {
    mode: 'file',
    contract_name: contractName.value.trim(),
    contract_type: contractType.value,
    file: selectedFile.value as File,
  })
}

function reset() {
  mode.value = 'text'
  contractName.value = ''
  contractType.value = 'software_development_agreement'
  content.value = ''
  uploadList.value = []
  selectedFile.value = null
}

defineExpose({ reset })
</script>

<template>
  <div class="grid gap-6 xl:grid-cols-[minmax(0,0.95fr)_minmax(0,1.05fr)]">
    <div class="space-y-4">
      <div class="inline-flex rounded-full border border-[var(--app-line)] bg-white p-1">
        <button
          type="button"
          class="rounded-full px-4 py-2 text-sm font-medium transition"
          :class="
            mode === 'text'
              ? 'bg-[var(--app-primary-soft)] text-[var(--app-primary-strong)]'
              : 'text-[var(--app-muted)] hover:text-[var(--app-ink)]'
          "
          @click="mode = 'text'"
        >
          粘贴正文
        </button>
        <button
          type="button"
          class="rounded-full px-4 py-2 text-sm font-medium transition"
          :class="
            mode === 'file'
              ? 'bg-[var(--app-primary-soft)] text-[var(--app-primary-strong)]'
              : 'text-[var(--app-muted)] hover:text-[var(--app-ink)]'
          "
          @click="mode = 'file'"
        >
          上传文件
        </button>
      </div>

      <div class="grid gap-4 md:grid-cols-2">
        <label class="space-y-2">
          <span class="field-label">合同名称</span>
          <el-input
            v-model="contractName"
            placeholder="例如：示例开发合同"
            maxlength="80"
            show-word-limit
          />
        </label>

        <label class="space-y-2">
          <span class="field-label">合同类型</span>
          <el-select v-model="contractType" placeholder="请选择合同类型">
            <el-option label="软件开发合同" value="software_development_agreement" />
            <el-option label="保密协议" value="nda" />
            <el-option label="暂未分类" value="unknown" />
          </el-select>
        </label>
      </div>
    </div>

    <div class="space-y-3">
      <template v-if="mode === 'text'">
        <span class="field-label">合同正文</span>
        <el-input
          v-model="content"
          type="textarea"
          :rows="8"
          resize="none"
          placeholder="粘贴需要审查的合同内容，系统会自动整理重点并给出下一步建议。"
        />
      </template>

      <template v-else>
        <span class="field-label">合同文件</span>
        <el-upload
          drag
          :auto-upload="false"
          :limit="1"
          :file-list="uploadList"
          accept=".txt,.docx,.pdf"
          :on-change="handleFileChange"
          :on-remove="handleFileRemove"
          :before-upload="() => false"
        >
          <el-icon class="text-2xl text-[var(--app-primary-strong)]"><UploadFilled /></el-icon>
          <div class="mt-3 text-sm font-medium text-[var(--app-ink)]">
            拖拽文件到这里，或点击选择文件
          </div>
          <template #tip>
            <p class="mt-2 text-xs text-[var(--app-muted)]">
              支持 `.txt`、`.docx`、`.pdf`，建议上传可复制文字的版本。
            </p>
          </template>
        </el-upload>
      </template>

      <div class="flex flex-wrap items-center justify-between gap-3 rounded-3xl bg-[var(--app-subtle)] px-4 py-3">
        <p class="text-sm leading-6 text-[var(--app-muted)]">
          提交后会生成合同摘要、重点风险和建议动作。若需要人工确认，页面会直接给出下一步入口。
        </p>
        <el-button type="primary" :loading="props.loading" @click="handleSubmit">
          提交审查
        </el-button>
      </div>
    </div>
  </div>
</template>
