import { expect, test } from '@playwright/test'

const initialKnowledgeState = {
  clause: [
    {
      id: 'existing_clause',
      title: '现有付款节点参考',
      source: '法务手册',
      summary: '现有条款会在新增、删除和导入回归里作为基线数据。',
      content: '付款节点应与明确交付物绑定。',
      tags: ['payment'],
      agent: 'finance',
    },
  ],
  precedent: [] as Array<Record<string, unknown>>,
}

test('knowledge page supports save, delete, and JSON import', async ({ page }) => {
  const knowledgeState = structuredClone(initialKnowledgeState)

  const buildSummary = () => ({
    clause_count: knowledgeState.clause.length,
    precedent_count: knowledgeState.precedent.length,
  })

  await page.addInitScript(({ token }) => {
    window.localStorage.setItem('aegis-workspace-admin-token', token)
    window.localStorage.removeItem('aegis-workspace-base-url')
  }, { token: 'local-access-token' })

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
        message: '已返回审查任务列表。',
        data: {
          items: [],
          count: 0,
        },
      },
    })
  })

  await page.route('**/v1/admin/overview*', async (route) => {
    await route.fulfill({
      json: {
        message: '已返回后台总览。',
        data: {
          recent_items: [],
          human_review_queue: [],
          generated_at: '2026-04-06T12:00:00Z',
        },
      },
    })
  })

  await page.route(/\/v1\/admin\/knowledge(?:\/import|\/[^/?]+)?(?:\?.*)?$/, async (route) => {
    const request = route.request()
    const url = new URL(request.url())
    const method = request.method()
    const path = url.pathname

    if (method === 'GET') {
      const category = (url.searchParams.get('category') ?? 'clause') as 'clause' | 'precedent'
      const query = (url.searchParams.get('q') ?? '').trim().toLowerCase()
      const items = knowledgeState[category].filter((item) => {
        if (!query) {
          return true
        }

        return [item.id, item.title, item.source, item.summary, item.content]
          .map((value) => String(value ?? '').toLowerCase())
          .some((value) => value.includes(query))
      })

      await route.fulfill({
        json: {
          message: '已返回知识库列表。',
          data: {
            items,
            count: items.length,
            summary: buildSummary(),
          },
        },
      })
      return
    }

    if (method === 'POST' && path.endsWith('/import')) {
      const body = request.postDataJSON() as {
        clauses?: Array<Record<string, unknown>>
        precedents?: Array<Record<string, unknown>>
      }
      knowledgeState.clause = Array.isArray(body.clauses) ? body.clauses : []
      knowledgeState.precedent = Array.isArray(body.precedents) ? body.precedents : []

      await route.fulfill({
        json: {
          message: '知识库已更新。',
          data: buildSummary(),
        },
      })
      return
    }

    if (method === 'POST') {
      const body = request.postDataJSON() as {
        category: 'clause' | 'precedent'
        snippet: Record<string, unknown>
      }
      const nextCategory = body.category ?? 'clause'
      const nextSnippet = body.snippet
      const items = knowledgeState[nextCategory]
      const existingIndex = items.findIndex((item) => item.id === nextSnippet.id)

      if (existingIndex >= 0) {
        items[existingIndex] = nextSnippet
      } else {
        items.unshift(nextSnippet)
      }

      await route.fulfill({
        json: {
          message: '知识片段已保存。',
        },
      })
      return
    }

    if (method === 'DELETE') {
      const category = (url.searchParams.get('category') ?? 'clause') as 'clause' | 'precedent'
      const snippetID = decodeURIComponent(path.split('/').pop() ?? '')
      knowledgeState[category] = knowledgeState[category].filter((item) => item.id !== snippetID)

      await route.fulfill({
        json: {
          message: '知识片段已删除。',
        },
      })
      return
    }

    await route.abort()
  })

  await page.goto('/knowledge')

  await expect(page.getByText('现有付款节点参考', { exact: true })).toBeVisible()

  await page.locator('[data-testid="knowledge-form-id"] input').fill('custom_clause_v2')
  await page.locator('[data-testid="knowledge-form-title"] input').fill('新增付款条款建议')
  await page.locator('[data-testid="knowledge-form-source"] input').fill('审查策略会')
  await page.locator('[data-testid="knowledge-form-summary"] textarea').fill('新增条目用于验证知识库页面可以直接维护内容。')
  await page.locator('[data-testid="knowledge-form-tags"] input').fill('payment, milestone')
  await page.getByTestId('knowledge-save').click()

  await expect(page.getByText('新增付款条款建议', { exact: true })).toBeVisible()

  await page.getByTestId('knowledge-delete-custom_clause_v2').click()
  await page.getByRole('dialog').getByRole('button', { name: '删除' }).click()

  await expect(page.getByText('新增付款条款建议', { exact: true })).toHaveCount(0)

  await page.locator('[data-testid="knowledge-import-payload"] textarea').fill(`{
    "clauses": [
      {
        "id": "imported_clause",
        "title": "导入后的付款节点建议",
        "source": "批量导入",
        "summary": "导入后应立即替换当前知识库内容。",
        "content": "新的知识条目会替换原有条目。",
        "tags": ["import"],
        "agent": "finance"
      }
    ],
    "precedents": []
  }`)
  await page.getByTestId('knowledge-import').click()

  await expect(page.getByText('导入后的付款节点建议', { exact: true })).toBeVisible()
  await expect(page.getByText('现有付款节点参考', { exact: true })).toHaveCount(0)
})
