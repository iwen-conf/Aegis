import { expect, request as playwrightRequest, test, type APIRequestContext } from '@playwright/test'
import { createServer, type Server } from 'node:http'
import { once } from 'node:events'

const apiBaseUrl = 'http://127.0.0.1:8080'
const mockBaseUrl = 'http://127.0.0.1:18080/v1'
const authHeaders = {
  Authorization: 'Bearer local-access-token',
}

let mockServer: Server

async function saveLLMSettings(api: APIRequestContext, payload: Record<string, unknown>) {
  const response = await api.put(`${apiBaseUrl}/v1/admin/settings/llm`, {
    headers: authHeaders,
    data: payload,
  })
  expect(response.ok()).toBeTruthy()
}

test.beforeAll(async () => {
  mockServer = createServer((req, res) => {
    const url = new URL(req.url ?? '/', 'http://127.0.0.1:18080')

    if (req.method === 'GET' && url.pathname === '/v1/models') {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({ data: [{ id: 'mock-gpt-1' }, { id: 'mock-gpt-2' }] }))
      return
    }

    if (req.method === 'POST' && url.pathname === '/v1/chat/completions') {
      res.writeHead(200, { 'Content-Type': 'application/json' })
      res.end(JSON.stringify({
        choices: [
          {
            message: {
              content: JSON.stringify({
                summary: '已完成模拟模型审查。',
                risk_items: [
                  {
                    title: '模拟风险提示',
                    risk_level: 'low',
                    description: '这是用于回归验证的模拟返回。',
                    recommendation: '保持当前设置。',
                    evidence_refs: ['模拟条目:demo'],
                  },
                ],
              }),
            },
          },
        ],
      }))
      return
    }

    res.writeHead(404, { 'Content-Type': 'application/json' })
    res.end(JSON.stringify({ message: 'not found' }))
  })

  mockServer.listen(18080, '127.0.0.1')
  await once(mockServer, 'listening')
})

test.afterAll(async () => {
  mockServer.close()
  await once(mockServer, 'close')
  const api = await playwrightRequest.newContext()
  await saveLLMSettings(api, {
    provider: 'rulebased',
    base_url: 'https://api.openai.com/v1',
    model: '',
    clear_api_key: true,
  })
  await api.dispose()
})

test.beforeEach(async ({ request }) => {
  await saveLLMSettings(request, {
    provider: 'rulebased',
    base_url: 'https://api.openai.com/v1',
    model: '',
    clear_api_key: true,
  })
})

test('can fetch model options and save external model settings', async ({ page, request }) => {
  await page.goto('/')
  await page.getByTestId('open-settings').click()
  await expect(page).toHaveURL(/\/settings$/)
  await page.getByTestId('settings-tab-llm').click()

  await expect(page.getByText('当前服务端使用内置审查模式。')).toBeVisible()

  await page.getByTestId('llm-provider-field').click()
  await page.getByText('OpenAI 兼容服务', { exact: true }).click()

  await page.locator('[data-testid="llm-base-url-field"] input').fill(mockBaseUrl)
  await page.locator('[data-testid="llm-api-key-field"] input').fill('demo-key')
  await page.getByTestId('fetch-llm-models').click()

  await expect(page.getByTestId('save-llm-settings')).toBeEnabled()

  const saveResponsePromise = page.waitForResponse((response) => {
    return response.request().method() === 'PUT' && response.url().endsWith('/v1/admin/settings/llm')
  })
  await page.getByTestId('save-llm-settings').click()
  const saveResponse = await saveResponsePromise
  expect(saveResponse.ok()).toBeTruthy()

  const response = await request.get(`${apiBaseUrl}/v1/admin/settings/llm`, {
    headers: authHeaders,
  })
  expect(response.ok()).toBeTruthy()

  const payload = await response.json()
  expect(payload.data.provider).toBe('openai_compatible')
  expect(payload.data.base_url).toBe(mockBaseUrl)
  expect(payload.data.model).toBe('mock-gpt-1')
  expect(payload.data.api_key_configured).toBe(true)
})

test('can clear a saved access key while staying on the built-in reviewer', async ({ page, request }) => {
  await saveLLMSettings(request, {
    provider: 'rulebased',
    base_url: 'https://api.openai.com/v1',
    api_key: 'seed-key',
    model: '',
  })

  await page.goto('/')
  await page.getByTestId('open-settings').click()
  await expect(page).toHaveURL(/\/settings$/)
  await page.getByTestId('settings-tab-llm').click()

  await expect(page.getByText('当前服务端使用内置审查模式，但仍保留了一份已保存的外部访问密钥。')).toBeVisible()
  await expect(page.getByTestId('clear-llm-api-key')).toBeEnabled()

  const clearResponsePromise = page.waitForResponse((response) => {
    return response.request().method() === 'PUT' && response.url().endsWith('/v1/admin/settings/llm')
  })
  await page.getByTestId('clear-llm-api-key').click()
  const clearResponse = await clearResponsePromise
  expect(clearResponse.ok()).toBeTruthy()

  const response = await request.get(`${apiBaseUrl}/v1/admin/settings/llm`, {
    headers: authHeaders,
  })
  expect(response.ok()).toBeTruthy()

  const payload = await response.json()
  expect(payload.data.provider).toBe('rulebased')
  expect(payload.data.api_key_configured).toBe(false)
})

test('can submit a contract with external model settings and see mock findings in the detail drawer', async ({ page, request }) => {
  await saveLLMSettings(request, {
    provider: 'openai_compatible',
    base_url: mockBaseUrl,
    api_key: 'demo-key',
    model: 'mock-gpt-1',
  })

  await page.goto('/submit')
  await page.locator('[data-testid="composer-contract-name-field"] input').fill('外部模型联调合同')
  await page.locator('[data-testid="composer-contract-content-field"] textarea').fill(
    '甲方：甲公司\n乙方：乙公司\n\n项目交付包括文档与源码，付款安排按里程碑执行。',
  )
  const createResponsePromise = page.waitForResponse((response) => {
    return response.request().method() === 'POST' && response.url().endsWith('/v1/reviews')
  })
  await page.getByTestId('composer-submit').click()
  const createResponse = await createResponsePromise
  expect(createResponse.ok()).toBeTruthy()

  const createdPayload = await createResponse.json()
  const taskID = createdPayload.data?.task_id as string
  expect(taskID).toBeTruthy()

  const detailResponse = await request.get(`${apiBaseUrl}/v1/reviews/${taskID}`, {
    headers: authHeaders,
  })
  expect(detailResponse.ok()).toBeTruthy()
  const detailPayload = await detailResponse.json()
  const summaries = (detailPayload.data?.findings ?? []).map((item: { summary?: string }) => item.summary)
  expect(summaries).toContain('已完成模拟模型审查。')
})
