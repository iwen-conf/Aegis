import { expect, test } from "@playwright/test";

const queueItem = {
  task_id: "queue-task-1",
  contract_name: "待处理同步合同",
  contract_type: "software_development_agreement",
  status: "awaiting_human_review",
  current_stage: "human_review",
  high_risk_count: 2,
  medium_risk_count: 1,
  low_risk_count: 0,
  updated_at: "2026-04-06T12:00:00Z",
  runtime: {
    task_id: "queue-task-1",
    status: "awaiting_human_review",
    current_stage: "human_review",
    needs_human_review: true,
    resume_action: "submit_human_review",
    updated_at_unix: 1775476800,
  },
  arbitration_applied: true,
  arbitration_feedback: "wrong",
  arbitration_summary: "仲裁复核认为该合同需要人工处理。",
};

const queueItemWithoutArbitration = {
  ...queueItem,
  task_id: "queue-task-2",
  contract_name: "普通待处理合同",
  arbitration_applied: false,
  arbitration_summary: "",
};

test("queue page uses the same workspace state as the sidebar badge", async ({
  page,
}) => {
  await page.addInitScript(
    ({ token }) => {
      window.localStorage.setItem("aegis-workspace-admin-token", token);
      window.localStorage.removeItem("aegis-workspace-base-url");
    },
    { token: "local-access-token" },
  );

  await page.route("**/healthz", async (route) => {
    await route.fulfill({
      json: {
        message: "服务运行正常。",
        data: { status: "ok" },
      },
    });
  });

  await page.route("**/v1/reviews*", async (route) => {
    await route.fulfill({
      json: {
        message: "已获取合同列表。",
        data: {
          items: [queueItemWithoutArbitration, queueItem],
          count: 2,
        },
      },
    });
  });

  await page.route("**/v1/admin/overview*", async (route) => {
    await route.fulfill({
      json: {
        message: "已获取工作台概览。",
        data: {
          status_counts: {
            total: 2,
            awaiting_human_review: 2,
          },
          recent_items: [queueItemWithoutArbitration, queueItem],
          human_review_queue: [queueItemWithoutArbitration, queueItem],
          generated_at: "2026-04-06T12:00:00Z",
        },
      },
    });
  });

  await page.route("**/v1/admin/knowledge*", async (route) => {
    await route.fulfill({
      json: {
        message: "已获取知识库列表。",
        data: {
          items: [],
          count: 0,
          summary: {
            clause_count: 0,
            precedent_count: 0,
          },
        },
      },
    });
  });

  await page.goto("/queue");

  await expect(page.getByTestId("queue-nav-badge")).toHaveText("2");
  await expect(page.getByTestId("queue-page-count")).toHaveText("2");
  await expect(
    page.getByText("优先处理需要纠正仲裁判断的合同。"),
  ).toBeVisible();
  await expect(
    page.getByText(queueItem.contract_name, { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByText(queueItemWithoutArbitration.contract_name, { exact: true }),
  ).toBeVisible();
  await expect(
    page.locator(".el-table__body-wrapper tbody tr").first(),
  ).toContainText(queueItem.contract_name);

  await page.getByTestId("queue-arbitration-filter").click();
  await expect(
    page.getByText(queueItem.contract_name, { exact: true }),
  ).toBeVisible();
  await expect(
    page.getByText(queueItemWithoutArbitration.contract_name, { exact: true }),
  ).not.toBeVisible();
});
