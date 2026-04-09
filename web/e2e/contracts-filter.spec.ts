import { expect, test } from '@playwright/test'

const reviewItems = [
  {
    task_id: 'task-main',
    contract_id: 'contract-main',
    project_id: 'project-main',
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
    project_id: 'project-main',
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
    arbitration_applied: true,
    arbitration_summary: '仲裁复核认为该补充协议需要人工确认。',
  },
  {
    task_id: 'task-other',
    contract_id: 'contract-other',
    project_id: 'project-other',
    project_name: '南区升级项目',
    contract_name: '运维服务合同',
    contract_type: 'software_development_agreement',
    status: 'pending',
    current_stage: 'specialist_review',
    high_risk_count: 0,
    medium_risk_count: 1,
    low_risk_count: 1,
    updated_at: '2026-04-07T08:30:00Z',
    runtime: {
      task_id: 'task-other',
      status: 'pending',
      current_stage: 'specialist_review',
      needs_human_review: false,
      updated_at_unix: 1775550600,
    },
  },
]

test('contracts page can filter by project id and contract id without affecting the displayed result set', async ({ page }) => {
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

  await page.route(/\/v1\/reviews(\?.*)?$/, async (route) => {
    const url = new URL(route.request().url())
    const query = (url.searchParams.get('q') ?? '').trim().toLowerCase()
    const status = (url.searchParams.get('status') ?? '').trim()
    const projectID = (url.searchParams.get('project_id') ?? '').trim()
    const contractID = (url.searchParams.get('contract_id') ?? '').trim()
    const arbitrationApplied = (url.searchParams.get('arbitration_applied') ?? '').trim()

    const items = reviewItems.filter((item) => {
      if (query && !item.contract_name.toLowerCase().includes(query)) {
        return false
      }
      if (status && item.status !== status) {
        return false
      }
      if (projectID && item.project_id !== projectID) {
        return false
      }
      if (contractID && item.contract_id !== contractID) {
        return false
      }
      if (arbitrationApplied === 'true' && !item.arbitration_applied) {
        return false
      }
      return true
    })

    await route.fulfill({
      json: {
        message: '已返回审查任务列表。',
        data: {
          items,
          count: items.length,
        },
      },
    })
  })

  await page.goto('/contracts')

  await expect(page.getByText('总包合同', { exact: true })).toBeVisible()
  await expect(page.getByText('运维服务合同', { exact: true })).toBeVisible()

  const arbitrationResponsePromise = page.waitForResponse((response) => {
    const url = new URL(response.url())
    return (
      response.request().method() === 'GET' &&
      url.pathname === '/v1/reviews' &&
      url.searchParams.get('arbitration_applied') === 'true'
    )
  })

  await page.getByTestId('contracts-arbitration-filter').click()
  await page.getByTestId('contracts-search-button').click()
  await arbitrationResponsePromise

  await expect(page.getByText('保密补充协议', { exact: true })).toBeVisible()
  await expect(page.getByText('总包合同', { exact: true })).not.toBeVisible()
  await expect(page.getByText('运维服务合同', { exact: true })).not.toBeVisible()

  await page.getByTestId('contracts-project-filter').fill('project-main')
  await page.getByTestId('contracts-contract-filter').fill('contract-side')

  const filteredResponsePromise = page.waitForResponse((response) => {
    const url = new URL(response.url())
    return (
      response.request().method() === 'GET' &&
      url.pathname === '/v1/reviews' &&
      url.searchParams.get('project_id') === 'project-main' &&
      url.searchParams.get('contract_id') === 'contract-side'
    )
  })

  await page.getByTestId('contracts-search-button').click()
  await filteredResponsePromise

  await expect(page.getByText('保密补充协议', { exact: true })).toBeVisible()
  await expect(page.getByText('总包合同', { exact: true })).not.toBeVisible()
  await expect(page.getByText('运维服务合同', { exact: true })).not.toBeVisible()

  const resetResponsePromise = page.waitForResponse((response) => {
    const url = new URL(response.url())
    return (
      response.request().method() === 'GET' &&
      url.pathname === '/v1/reviews' &&
      !url.searchParams.get('project_id') &&
      !url.searchParams.get('contract_id')
    )
  })

  await page.getByTestId('contracts-reset-button').click()
  await resetResponsePromise

  await expect(page.getByText('总包合同', { exact: true })).toBeVisible()
  await expect(page.getByText('运维服务合同', { exact: true })).toBeVisible()
})
