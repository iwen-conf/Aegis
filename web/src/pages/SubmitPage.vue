<script setup lang="ts">
import { ref } from 'vue'
import { ElAlert } from 'element-plus'

import ReviewComposer from '@/components/ReviewComposer.vue'
import SectionPanel from '@/components/SectionPanel.vue'
import { useAegisWorkspace } from '@/composables/useAegisWorkspace'
import type { CreateReviewSubmission } from '@/types/aegis'
import { useRouter } from 'vue-router'

const workspace = useAegisWorkspace()
const router = useRouter()
const composerRef = ref<InstanceType<typeof ReviewComposer> | null>(null)

async function handleComposerSubmit(payload: CreateReviewSubmission) {
  await workspace.submitReview(payload)
  composerRef.value?.reset()
  // Navigate to contracts list after submission
  router.push('/contracts')
}
</script>

<template>
  <div class="app-page app-page-narrow">
    <div class="app-page-header">
      <h2 class="app-page-title">提交合同</h2>
      <p class="app-page-copy">
        粘贴正文或上传文件后即可开始审查。
      </p>
    </div>

    <SectionPanel
      title="提交"
      description="填写后直接提交。"
    >
      <ElAlert
        v-if="workspace.createError.value"
        data-testid="submit-create-error"
        class="mb-4"
        type="error"
        title="提交没有完成"
        :description="workspace.createError.value"
        :closable="false"
        show-icon
      />

      <ReviewComposer
        ref="composerRef"
        :loading="workspace.loading.create"
        @submit="handleComposerSubmit"
      />
    </SectionPanel>

    <div class="glass-card glass-card-glow p-5">
      <h3 class="app-block-title mb-3">提交说明</h3>
      <ul class="space-y-2 text-sm text-[var(--app-muted-strong)]">
        <li class="flex items-start gap-2">
          <span class="mt-1 h-1.5 w-1.5 rounded-full bg-[var(--app-primary)] shrink-0" />
          支持直接粘贴合同正文。
        </li>
        <li class="flex items-start gap-2">
          <span class="mt-1 h-1.5 w-1.5 rounded-full bg-[var(--app-primary)] shrink-0" />
          也可上传 PDF、Word 或文本文件。
        </li>
      </ul>
    </div>
  </div>
</template>
