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
  <div class="mx-auto max-w-3xl space-y-6 animate-fade-in">
    <!-- Page header -->
    <div>
      <h2 class="text-xl font-bold tracking-[-0.03em] text-[var(--app-ink)]">提交合同</h2>
      <p class="mt-1 text-sm text-[var(--app-muted)]">
        支持粘贴正文或上传文件，系统会自动整理重点并给出下一步建议。
      </p>
    </div>

    <SectionPanel
      title="新建审查"
      description="填写合同信息后提交，将自动进入审查流程。"
    >
      <ElAlert
        v-if="workspace.createError.value"
        data-testid="submit-create-error"
        class="mb-4"
        type="error"
        title="本次提交没有完成"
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

    <!-- Tips -->
    <div class="glass-card glass-card-glow p-5">
      <h3 class="text-sm font-semibold text-[var(--app-ink)] mb-3">💡 使用提示</h3>
      <ul class="space-y-2 text-sm text-[var(--app-muted-strong)]">
        <li class="flex items-start gap-2">
          <span class="mt-1 h-1.5 w-1.5 rounded-full bg-[var(--app-primary)] shrink-0" />
          可以粘贴完整合同正文，支持中英文混合。
        </li>
        <li class="flex items-start gap-2">
          <span class="mt-1 h-1.5 w-1.5 rounded-full bg-[var(--app-primary)] shrink-0" />
          也可上传 PDF、Word 等文件格式。
        </li>
        <li class="flex items-start gap-2">
          <span class="mt-1 h-1.5 w-1.5 rounded-full bg-[var(--app-primary)] shrink-0" />
          提交后系统自动生成摘要、风险和建议动作。
        </li>
      </ul>
    </div>
  </div>
</template>
