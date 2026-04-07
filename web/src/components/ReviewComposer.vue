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
const projectID = ref('')
const projectName = ref('')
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
    notifyWarning('先填写合同名称。')
    return
  }

  if (mode.value === 'text' && !content.value.trim()) {
    notifyWarning('先填写合同正文。')
    return
  }

  if (mode.value === 'text') {
    emit('submit', {
      mode: 'text',
      contract_name: contractName.value.trim(),
      contract_type: contractType.value,
      project_id: projectID.value.trim() || undefined,
      project_name: projectName.value.trim() || undefined,
      content: content.value.trim(),
    })
    return
  }

  if (!currentFile) {
    notifyWarning('先选择合同文件。')
    return
  }
  if (currentFile.size > MAX_REVIEW_UPLOAD_FILE_BYTES) {
    notifyWarning(`文件不能超过 ${MAX_REVIEW_UPLOAD_FILE_LABEL}。`)
    return
  }

  emit('submit', {
    mode: 'file',
    contract_name: contractName.value.trim(),
    contract_type: contractType.value,
    project_id: projectID.value.trim() || undefined,
    project_name: projectName.value.trim() || undefined,
    file: currentFile as File,
  })
}

function reset() {
  mode.value = 'text'
  contractName.value = ''
  contractType.value = 'software_development_agreement'
  projectID.value = ''
  projectName.value = ''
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
    notifyWarning(`文件不能超过 ${MAX_REVIEW_UPLOAD_FILE_LABEL}。`)
    return
  }

  selectedFile.value = nextFile
}

defineExpose({ reset })
</script>

<template>
  <div class="app-form-shell">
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
      <div class="app-form-grid-two">
        <ElFormItem label="合同名称" data-testid="composer-contract-name-field">
          <ElInput
            v-model="contractName"
            data-testid="composer-contract-name"
            placeholder="填写合同名称"
            :maxlength="80"
            show-word-limit
          />
        </ElFormItem>

        <ElFormItem label="合同类型" data-testid="composer-contract-type-field">
          <ElSelect
            v-model="contractType"
            data-testid="composer-contract-type"
            placeholder="选择合同类型"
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

      <div class="app-form-grid-two">
        <ElFormItem label="项目名称">
          <ElInput
            v-model="projectName"
            placeholder="可选，用于新建项目上下文"
            :maxlength="80"
            show-word-limit
          />
        </ElFormItem>

        <ElFormItem label="项目编号">
          <ElInput
            v-model="projectID"
            placeholder="可选，用于关联已有项目"
          />
        </ElFormItem>
      </div>
    </ElForm>

    <div class="app-form-shell">
      <template v-if="mode === 'text'">
        <div data-testid="composer-contract-content-field">
          <ElInput
            v-model="content"
            data-testid="composer-contract-content"
            type="textarea"
            :rows="6"
            resize="vertical"
            placeholder="粘贴合同正文"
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
            支持 `.txt`、`.docx`、`.pdf`，最大 {{ MAX_REVIEW_UPLOAD_FILE_LABEL }}。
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

    <div class="app-form-card flex items-center justify-between gap-4">
      <p class="text-sm text-[var(--app-muted)]">
        新项目可只填写项目名称；同一工程下的后续合同可直接填写项目编号继续关联。
      </p>
      <ElButton type="primary" data-testid="composer-submit" :loading="props.loading" @click="handleSubmit">
        提交
      </ElButton>
    </div>
  </div>
</template>
