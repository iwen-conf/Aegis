import { expect, test } from '@playwright/test'

const projectID = 'project-aegis-001'

const listItems = [
  {
    task_id: 'task-main',
    contract_id: 'contract-main',
    project_id: projectID,
    project_name: '滨江改造工程',
    contract_name: '总包合同',
    contract_type: 'software_development_agreement',
    status: 'completed',
    current_stage: 'report',
    high_risk_count: 1,
    medium_risk_count: 1,
    low_risk_count: 0,
    updated_at: '2026-04-07T09:00:00Z',
    runtime: {
      task_id: 'task-main',
      status: 'completed',
      current_stage: 'report',
      needs_human_review: false,
      updated_at_unix: 1775552400,
    },
  },
  {
    task_id: 'task-side',
    contract_id: 'contract-side',
    project_id: projectID,
    project_name: '滨江改造工程',
    contract_name: '保密补充协议',
    contract_type: 'nda',
    status: 'awaiting_human_review',
    current_stage: 'human_review',
    high_risk_count: 2,
    medium_risk_count: 0,
    low_risk_count: 0,
    updated_at: '2026-04-07T10:00:00Z',
    runtime: {
      task_id: 'task-side',
      status: 'awaiting_human_review',
      current_stage: 'human_review',
      needs_human_review: true,
      resume_action: 'submit_human_review',
      updated_at_unix: 1775556000,
    },
  },
]

function buildTaskDetail(taskID: 'task-main' | 'task-side') {
  const current = taskID === 'task-main' ? listItems[0] : listItems[1]
  return {
    ...current,
    original_text:
      taskID === 'task-main'
        ? '项目交付包括源码、部署文档和验收说明。'
        : '双方应对项目资料承担保密义务。',
    findings: [],
    risk_items: [],
    pending_questions: [],
    validation_errors: [],
    rule_hits: [],
    project_context: {
      project_id: projectID,
      project_name: '滨江改造工程',
      generated_at: '2026-04-07T10:00:00Z',
      contracts: [
        {
          contract_id: 'contract-main',
          task_id: 'task-main',
          contract_name: '总包合同',
          contract_type: 'software_development_agreement',
          status: 'completed',
          current_stage: 'report',
          high_risk_count: 1,
          medium_risk_count: 1,
          low_risk_count: 0,
          report_summary: '当前版本已生成主合同审查结果。',
          content_excerpt: '项目交付包括源码、部署文档和验收说明。',
          updated_at: '2026-04-07T09:00:00Z',
        },
        {
          contract_id: 'contract-side',
          task_id: 'task-side',
          contract_name: '保密补充协议',
          contract_type: 'nda',
          status: 'awaiting_human_review',
          current_stage: 'human_review',
          high_risk_count: 2,
          medium_risk_count: 0,
          low_risk_count: 0,
          report_summary: '当前补充协议仍待人工确认披露边界。',
          content_excerpt: '双方应对项目资料承担保密义务。',
          updated_at: '2026-04-07T10:00:00Z',
        },
      ],
    },
  }
}

function buildReport(taskID: 'task-main' | 'task-side') {
  return {
    task_id: taskID,
    summary:
      taskID === 'task-main'
        ? '主合同结果已生成。'
        : '补充协议需要人工确认。',
    recommended_next_step:
      taskID === 'task-main'
        ? '继续核对配套协议。'
        : '先完成人工处理，再继续推进。',
    counts: {
      high: taskID === 'task-main' ? 1 : 2,
      medium: taskID === 'task-main' ? 1 : 0,
      low: 0,
    },
    risk_items: [],
    human_review_applied: false,
    generated_at: '2026-04-07T10:00:00Z',
  }
}

test('detail drawer shows linked project contracts and can switch between them', async ({ page }) => {
  await page.addInitScript(() => {
    window.localStorage.removeItem('aegis-workspace-admin-token')
    window.localStorage.removeItem('aegis-workspace-base-url')
  })

  await page.route('**/healthz', async (route) => {
    await route.fulfill({
      json: {
        message: '服务运行正常。',
        data: { status: 'ok' },
      },
    })
  })

  await page.route('**/v1/reviews/task-main/versions', async (route) => {
    await route.fulfill({
      json: {
        message: '已返回版本列表。',
        data: { items: [listItems[0]], count: 1 },
      },
    })
  })

  await page.route('**/v1/reviews/task-side/versions', async (route) => {
    await route.fulfill({
      json: {
        message: '已返回版本列表。',
        data: { items: [listItems[1]], count: 1 },
      },
    })
  })

  await page.route('**/v1/reviews/task-main/report', async (route) => {
    await route.fulfill({
      json: {
        message: '已返回审查报告。',
        data: buildReport('task-main'),
      },
    })
  })

  await page.route('**/v1/reviews/task-side/report', async (route) => {
    await route.fulfill({
      json: {
        message: '已返回审查报告。',
        data: buildReport('task-side'),
      },
    })
  })

  await page.route('**/v1/reviews/task-main', async (route) => {
    await route.fulfill({
      json: {
        message: '已返回当前审查结果。',
        data: buildTaskDetail('task-main'),
        runtime: listItems[0].runtime,
      },
    })
  })

  await page.route('**/v1/reviews/task-side', async (route) => {
    await route.fulfill({
      json: {
        message: '已返回当前审查结果。',
        data: buildTaskDetail('task-side'),
        runtime: listItems[1].runtime,
      },
    })
  })

  await page.route(/\/v1\/reviews(\?.*)?$/, async (route) => {
    await route.fulfill({
      json: {
        message: '已返回审查任务列表。',
        data: {
          items: listItems,
          count: listItems.length,
        },
      },
    })
  })

  await page.goto('/contracts?task=task-main')

  const drawer = page.locator('.app-drawer-shell')
  await expect(drawer.locator('h2.app-page-title').filter({ hasText: '总包合同' })).toBeVisible()
  await expect(page.getByTestId('linked-project-contracts')).toContainText('保密补充协议')

  await page
    .getByTestId('linked-project-contract-card')
    .filter({ hasText: '保密补充协议' })
    .click()

  await expect(drawer.locator('h2.app-page-title').filter({ hasText: '保密补充协议' })).toBeVisible()
  await expect(page.getByTestId('linked-project-contracts')).toContainText('总包合同')
})
