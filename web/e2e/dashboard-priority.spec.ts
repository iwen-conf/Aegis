import { expect, test } from "@playwright/test";

const wrongArbitrationItem = {
  task_id: "dash-task-1",
  contract_name: "付款节点争议合同",
  contract_type: "software_development_agreement",
  status: "awaiting_human_review",
  current_stage: "human_review",
  high_risk_count: 2,
  medium_risk_count: 1,
  low_risk_count: 0,
  arbitration_applied: true,
  arbitration_feedback: "wrong",
  arbitration_summary: "仲裁复核认为付款节点与验收节点不一致。",
  updated_at: "2026-04-08T09:00:00Z",
  runtime: {
    task_id: "dash-task-1",
    status: "awaiting_human_review",
    current_stage: "human_review",
    needs_human_review: true,
    resume_action: "submit_human_review",
    updated_at_unix: 1775638800,
  },
};

const plainQueueItem = {
  task_id: "dash-task-2",
  contract_name: "普通待处理合同",
  contract_type: "nda",
  status: "awaiting_human_review",
  current_stage: "human_review",
  high_risk_count: 1,
  medium_risk_count: 0,
  low_risk_count: 0,
  arbitration_applied: false,
  updated_at: "2026-04-08T10:00:00Z",
  runtime: {
    task_id: "dash-task-2",
    status: "awaiting_human_review",
    current_stage: "human_review",
    needs_human_review: true,
    resume_action: "submit_human_review",
    updated_at_unix: 1775642400,
  },
};

test("dashboard prioritizes wrong arbitration items ahead of normal queue items", async ({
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
          items: [plainQueueItem, wrongArbitrationItem],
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
            pending: 0,
            completed: 0,
          },
          automation_counts: {
            arbitration_applied: 1,
            arbitration_rate: 0.5,
            arbitrated_escalation_rate: 1,
          },
          recent_items: [plainQueueItem, wrongArbitrationItem],
          human_review_queue: [plainQueueItem, wrongArbitrationItem],
          generated_at: "2026-04-08T10:00:00Z",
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

  await page.goto("/");

  await expect(page.getByText("先处理需要纠正仲裁判断的合同")).toBeVisible();
  await expect(page.getByTestId("dashboard-primary-priority")).toHaveText(
    "优先纠偏",
  );
  await expect(page.getByTestId("dashboard-primary-title")).toHaveText(
    wrongArbitrationItem.contract_name,
  );
});
