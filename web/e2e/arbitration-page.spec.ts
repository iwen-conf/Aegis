import { expect, test } from "@playwright/test";

const wrongArbitrationItem = {
  task_id: "arb-task-1",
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
  arbitration_reasons: ["付款与交付冲突"],
  updated_at: "2026-04-08T09:00:00Z",
  runtime: {
    task_id: "arb-task-1",
    status: "awaiting_human_review",
    current_stage: "human_review",
    needs_human_review: true,
    resume_action: "submit_human_review",
    updated_at_unix: 1775638800,
  },
};

const confirmedSameReasonItem = {
  task_id: "arb-task-3",
  contract_name: "付款节点补充协议",
  contract_type: "software_development_agreement",
  status: "completed",
  current_stage: "report",
  high_risk_count: 1,
  medium_risk_count: 0,
  low_risk_count: 0,
  arbitration_applied: true,
  arbitration_feedback: "correct",
  arbitration_summary: "仲裁复核认为付款节点已经补齐，可归档。",
  arbitration_reasons: ["付款与交付冲突"],
  updated_at: "2026-04-08T09:30:00Z",
  runtime: {
    task_id: "arb-task-3",
    status: "completed",
    current_stage: "report",
    needs_human_review: false,
    updated_at_unix: 1775640600,
  },
};

const confirmedOwnershipItem = {
  task_id: "arb-task-2",
  contract_name: "成果归属补充协议",
  contract_type: "nda",
  status: "completed",
  current_stage: "report",
  high_risk_count: 1,
  medium_risk_count: 0,
  low_risk_count: 0,
  arbitration_applied: true,
  arbitration_feedback: "correct",
  arbitration_summary: "仲裁复核认为成果归属已明确，可直接归档。",
  arbitration_reasons: ["成果归属冲突"],
  updated_at: "2026-04-08T10:00:00Z",
  runtime: {
    task_id: "arb-task-2",
    status: "completed",
    current_stage: "report",
    needs_human_review: false,
    updated_at_unix: 1775642400,
  },
};

const arbitratedItems = [
  confirmedOwnershipItem,
  confirmedSameReasonItem,
  wrongArbitrationItem,
];

test("arbitration workbench lists arbitrated tasks and supports status filtering", async ({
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

  await page.route(/\/v1\/reviews(\?.*)?$/, async (route) => {
    const url = new URL(route.request().url());
    const arbitrationApplied = url.searchParams.get("arbitration_applied");
    const arbitrationFeedback = url.searchParams.get("arbitration_feedback");
    const status = url.searchParams.get("status");

    let items = arbitratedItems;
    if (arbitrationApplied === "true") {
      items = arbitratedItems;
    }
    if (status) {
      items = items.filter((item) => item.status === status);
    }
    if (arbitrationFeedback) {
      items = items.filter(
        (item) => item.arbitration_feedback === arbitrationFeedback,
      );
    }

    await route.fulfill({
      json: {
        message: "已返回审查任务列表。",
        data: {
          items,
          count: items.length,
        },
      },
    });
  });

  await page.route("**/v1/admin/overview*", async (route) => {
    await route.fulfill({
      json: {
        message: "已获取工作台概览。",
        data: {
          automation_counts: {
            arbitration_applied: 3,
            arbitration_rate: 0.5,
            arbitrated_escalation_rate: 0.5,
          },
          human_review_queue: [wrongArbitrationItem],
          recent_items: arbitratedItems,
          generated_at: "2026-04-08T09:00:00Z",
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

  await page.route("**/v1/reviews/arb-task-1", async (route) => {
    await route.fulfill({
      json: {
        message: "已返回审查任务详情。",
        data: {
          ...wrongArbitrationItem,
          findings: [],
          risk_items: [],
          pending_questions: ["请确认付款节点与验收节点是否逐项绑定。"],
        },
        runtime: wrongArbitrationItem.runtime,
      },
    });
  });

  await page.route("**/v1/reviews/arb-task-1/versions", async (route) => {
    await route.fulfill({
      json: {
        message: "已返回版本列表。",
        data: {
          items: [wrongArbitrationItem, confirmedSameReasonItem],
          count: 2,
        },
      },
    });
  });

  await page.route("**/v1/reviews/arb-task-1/report", async (route) => {
    await route.fulfill({
      json: {
        message: "已返回报告。",
        data: {
          task_id: "arb-task-1",
          summary: "系统已完成初步审查。",
          arbitration_summary: wrongArbitrationItem.arbitration_summary,
          arbitration_reasons: wrongArbitrationItem.arbitration_reasons,
          recommended_next_step: "请先处理待确认问题。",
          counts: { high: 2, medium: 1, low: 0 },
          risk_items: [],
          pending_questions: ["请确认付款节点与验收节点是否逐项绑定。"],
          arbitration_applied: true,
          generated_at: "2026-04-08T09:00:00Z",
        },
      },
    });
  });

  await page.goto("/arbitration");

  await expect(
    page.getByRole("heading", { name: "付款节点争议合同" }),
  ).toBeVisible();
  await expect(page.getByText("优先纠偏", { exact: true })).toBeVisible();
  await expect(page.locator(".delivery-meta-card").nth(1)).toContainText("50%");
  await expect(page.locator(".delivery-meta-card").nth(2)).toContainText("50%");
  await expect(page.locator(".app-block-title.mt-3 + p")).toContainText(
    "仲裁复核认为付款节点与验收节点不一致。",
  );
  await expect(page.getByText("付款与交付冲突")).toBeVisible();

  const filteredResponsePromise = page.waitForResponse((response) => {
    const url = new URL(response.url());
    return (
      response.request().method() === "GET" &&
      url.pathname === "/v1/reviews" &&
      url.searchParams.get("arbitration_applied") === "true" &&
      url.searchParams.get("status") === "completed"
    );
  });

  await page.getByTestId("arbitration-status-filter").click();
  await page
    .locator(".el-select-dropdown:visible")
    .last()
    .getByText("已完成", { exact: true })
    .click();
  await filteredResponsePromise;

  await expect(
    page.getByRole("link", { name: /成果归属补充协议/ }),
  ).toBeVisible();
  await expect(
    page.getByRole("heading", { name: "付款节点争议合同" }),
  ).not.toBeVisible();

  await page.getByTestId("arbitration-status-filter").click();
  await page
    .locator(".el-select-dropdown:visible")
    .last()
    .getByText("待处理", { exact: true })
    .click();
  await expect(page.getByText("付款与交付冲突")).toBeVisible();

  const feedbackResponsePromise = page.waitForResponse((response) => {
    const url = new URL(response.url());
    return (
      response.request().method() === "GET" &&
      url.pathname === "/v1/reviews" &&
      url.searchParams.get("arbitration_applied") === "true" &&
      url.searchParams.get("arbitration_feedback") === "wrong"
    );
  });

  await page.getByTestId("arbitration-feedback-filter").click();
  await page
    .locator(".el-select-dropdown:visible")
    .last()
    .getByText("判断有误", { exact: true })
    .click();
  await feedbackResponsePromise;

  await expect(
    page.getByRole("heading", { name: "付款节点争议合同" }),
  ).toBeVisible();
  await expect(
    page.getByRole("link", { name: /成果归属补充协议/ }),
  ).not.toBeVisible();

  const priorityResponsePromise = page.waitForResponse((response) => {
    return (
      response.request().method() === "GET" &&
      response.url().endsWith("/v1/reviews/arb-task-1")
    );
  });
  await page.getByRole("button", { name: "打开本组优先项" }).first().click();
  await priorityResponsePromise;
  await expect(
    page.getByText("请确认付款节点与验收节点是否逐项绑定。"),
  ).toBeVisible();
});
