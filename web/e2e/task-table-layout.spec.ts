import { expect, test } from '@playwright/test'

const rows = [
  {
    task_id: 'task-1',
    contract_name: '跨区域合作与交付安排确认合同',
    contract_type: 'software_development_agreement',
    status: 'awaiting_human_review',
    current_stage: 'human_review',
    high_risk_count: 3,
    medium_risk_count: 2,
    low_risk_count: 1,
    updated_at: '2026-04-06T12:00:00Z',
    runtime: {
      task_id: 'task-1',
      status: 'awaiting_human_review',
      current_stage: 'human_review',
      needs_human_review: true,
      resume_action: 'submit_human_review',
      updated_at_unix: 1775476800,
    },
  },
  {
    task_id: 'task-2',
    contract_name: '年度框架采购与验收服务协议',
    contract_type: 'nda',
    status: 'pending',
    current_stage: 'specialist_review',
    high_risk_count: 1,
    medium_risk_count: 1,
    low_risk_count: 0,
    updated_at: '2026-04-06T10:30:00Z',
    runtime: {
      task_id: 'task-2',
      status: 'pending',
      current_stage: 'specialist_review',
      updated_at_unix: 1775471400,
    },
  },
]

test('task table keeps header cells aligned with body cells', async ({ page }) => {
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

  await page.route('**/v1/reviews*', async (route) => {
    await route.fulfill({
      json: {
        message: '已获取合同列表。',
        data: {
          items: rows,
          count: rows.length,
        },
      },
    })
  })

  await page.goto('/contracts')

  await expect(page.getByText(rows[0].contract_name, { exact: true })).toBeVisible()

  const headerCells = page.locator('.task-table .el-table__header-wrapper th')
  const bodyCells = page.locator('.task-table .el-table__body-wrapper tbody tr').first().locator('td')

  await expect(headerCells).toHaveCount(5)
  await expect(bodyCells).toHaveCount(5)

  const headerBoxes = await headerCells.evaluateAll((elements) =>
    elements.map((element) => {
      const rect = element.getBoundingClientRect()
      return { left: rect.left, right: rect.right }
    }),
  )
  const bodyBoxes = await bodyCells.evaluateAll((elements) =>
    elements.map((element) => {
      const rect = element.getBoundingClientRect()
      return { left: rect.left, right: rect.right }
    }),
  )

  for (let index = 0; index < headerBoxes.length; index += 1) {
    expect(Math.abs(headerBoxes[index].left - bodyBoxes[index].left)).toBeLessThanOrEqual(1)
    expect(Math.abs(headerBoxes[index].right - bodyBoxes[index].right)).toBeLessThanOrEqual(1)
  }
})
