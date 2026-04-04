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
const contractTypeOptions = [
  { label: '软件开发合同', value: 'software_development_agreement' },
  { label: '保密协议', value: 'nda' },
  { label: '暂未分类', value: 'unknown' },
] satisfies Array<{ label: string; value: ContractType }>

function handleSubmit() {
  if (!contractName.value.trim()) {
    notifyWarning('请先填写合同名称。')
    return
  }

  if (mode.value === 'text' && !content.value.trim()) {
    notifyWarning('请补充合同正文后再提交。')
    return
  }

  if (mode.value === 'file' && !selectedFile.value) {
    notifyWarning('请选择要提交的合同文件。')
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
  selectedFile.value = null
}

function handleFileSelection(file: { raw?: File }) {
  selectedFile.value = file.raw ?? null
}

defineExpose({ reset })
</script>

<template>
  <div class="grid gap-6 xl:grid-cols-[minmax(0,0.95fr)_minmax(0,1.05fr)]">
    <div class="space-y-4">
      <ElRadioGroup v-model="mode" size="large">
        <ElRadioButton value="text">
          粘贴正文
        </ElRadioButton>
        <ElRadioButton value="file">
          上传文件
        </ElRadioButton>
      </ElRadioGroup>

      <ElForm label-position="top">
        <div class="grid gap-4 md:grid-cols-2">
          <ElFormItem label="合同名称">
            <ElInput
              v-model="contractName"
              placeholder="例如：示例开发合同"
              :maxlength="80"
              show-word-limit
            />
          </ElFormItem>

          <ElFormItem label="合同类型">
            <ElSelect v-model="contractType" placeholder="请选择合同类型">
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
    </div>

    <div class="space-y-3">
      <template v-if="mode === 'text'">
        <span class="field-label">合同正文</span>
        <ElInput
          v-model="content"
          type="textarea"
          :rows="8"
          resize="vertical"
          placeholder="粘贴需要审查的合同内容，系统会自动整理重点并给出下一步建议。"
        />
      </template>

      <template v-else>
        <span class="field-label">合同文件</span>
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
            支持 `.txt`、`.docx`、`.pdf`，建议上传可复制文字的版本。
          </ElText>
        </ElUpload>

        <div
          v-if="selectedFile"
          class="flex items-center justify-between gap-3 rounded-[10px] bg-[var(--app-subtle)] px-4 py-3"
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

      <div class="flex flex-wrap items-center justify-between gap-3 rounded-[14px] bg-[var(--app-subtle)] px-4 py-3">
        <p class="text-sm leading-6 text-[var(--app-muted)]">
          提交后会生成合同摘要、重点风险和建议动作。若需要人工确认，页面会直接给出下一步入口。
        </p>
        <ElButton type="primary" :loading="props.loading" @click="handleSubmit">
          提交审查
        </ElButton>
      </div>
    </div>
  </div>
</template>
