import { expect, test } from "@playwright/test";

const taskSummary = {
  task_id: "arb-feedback-task",
  contract_name: "仲裁反馈验证合同",
  contract_type: "software_development_agreement",
  status: "awaiting_human_review",
  current_stage: "human_review",
  high_risk_count: 2,
  medium_risk_count: 1,
  low_risk_count: 0,
  arbitration_applied: true,
  arbitration_summary: "仲裁复核认为付款节点与验收节点存在冲突。",
  arbitration_reasons: ["付款与交付冲突"],
  updated_at: "2026-04-08T10:00:00Z",
  runtime: {
    task_id: "arb-feedback-task",
    status: "awaiting_human_review",
    current_stage: "human_review",
    needs_human_review: true,
    resume_action: "submit_human_review",
    updated_at_unix: 1775642400,
  },
};

test("human review submission writes arbitration feedback back to the API payload", async ({
  page,
}) => {
  let submittedPayload: Record<string, unknown> | null = null;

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
    await route.fulfill({
      json: {
        message: "已返回审查任务列表。",
        data: {
          items: [taskSummary],
          count: 1,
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
            arbitration_applied: 1,
            arbitration_rate: 1,
            arbitrated_escalation_rate: 1,
          },
          human_review_queue: [taskSummary],
          recent_items: [taskSummary],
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

  await page.route("**/v1/reviews/arb-feedback-task", async (route) => {
    if (route.request().method() !== "GET") {
      await route.fallback();
      return;
    }

    await route.fulfill({
      json: {
        message: "已返回审查任务详情。",
        data: {
          ...taskSummary,
          findings: [
            {
              agent: "system",
              kind: "arbitration",
              summary: "仲裁复核认为付款节点与验收节点存在冲突。",
              risk_items: [],
            },
          ],
          risk_items: [],
          pending_questions: ["请确认付款节点是否与验收节点逐项绑定。"],
          report: {
            task_id: "arb-feedback-task",
            summary: "系统已完成初步审查，当前任务正在等待人工复核。",
            arbitration_summary: "仲裁复核认为付款节点与验收节点存在冲突。",
            arbitration_reasons: ["付款与交付冲突"],
            recommended_next_step:
              "请优先核对仲裁结论和待确认问题，再决定是否继续推进。",
            counts: { high: 2, medium: 1, low: 0 },
            risk_items: [],
            pending_questions: ["请确认付款节点是否与验收节点逐项绑定。"],
            arbitration_applied: true,
            generated_at: "2026-04-08T10:00:00Z",
          },
        },
        runtime: taskSummary.runtime,
      },
    });
  });

  await page.route("**/v1/reviews/arb-feedback-task/runtime", async (route) => {
    await route.fulfill({
      json: {
        message: "已返回当前运行状态。",
        data: taskSummary.runtime,
        runtime: taskSummary.runtime,
      },
    });
  });

  await page.route(
    "**/v1/reviews/arb-feedback-task/versions",
    async (route) => {
      await route.fulfill({
        json: {
          message: "已返回版本列表。",
          data: {
            items: [taskSummary],
            count: 1,
          },
        },
      });
    },
  );

  await page.route("**/v1/reviews/arb-feedback-task/report", async (route) => {
    await route.fulfill({
      json: {
        message: "已返回报告。",
        data: {
          task_id: "arb-feedback-task",
          summary: submittedPayload
            ? "人工复核已完成，处理结论为：需调整。 人工认为仲裁结论需要纠正。"
            : "系统已完成初步审查。",
          arbitration_summary: "仲裁复核认为付款节点与验收节点存在冲突。",
          arbitration_reasons: ["付款与交付冲突"],
          arbitration_feedback: submittedPayload?.arbitration_feedback,
          recommended_next_step:
            "请优先核对仲裁结论和待确认问题，再决定是否继续推进。",
          counts: { high: 2, medium: 1, low: 0 },
          risk_items: [],
          pending_questions: ["请确认付款节点是否与验收节点逐项绑定。"],
          arbitration_applied: true,
          generated_at: "2026-04-08T10:00:00Z",
        },
      },
    });
  });

  await page.route("**/v1/reviews/arb-feedback-task/resume", async (route) => {
    submittedPayload = route.request().postDataJSON();

    await route.fulfill({
      json: {
        message: "人工复核结果已记录。",
        data: {
          ...taskSummary,
          status: "completed",
          current_stage: "report",
          human_decision: {
            reviewer: submittedPayload?.reviewer,
            action: submittedPayload?.action,
            notes: submittedPayload?.notes,
            arbitration_feedback: submittedPayload?.arbitration_feedback,
            decided_at: "2026-04-08T10:05:00Z",
          },
          report: {
            task_id: "arb-feedback-task",
            summary:
              "人工复核已完成，处理结论为：需调整。 人工认为仲裁结论需要纠正。",
            arbitration_summary: "仲裁复核认为付款节点与验收节点存在冲突。",
            arbitration_reasons: ["付款与交付冲突"],
            arbitration_feedback: submittedPayload?.arbitration_feedback,
            recommended_next_step: "请结合人工复核意见确定最终签署策略。",
            counts: { high: 2, medium: 1, low: 0 },
            risk_items: [],
            pending_questions: ["请确认付款节点是否与验收节点逐项绑定。"],
            human_review_applied: true,
            arbitration_applied: true,
            generated_at: "2026-04-08T10:05:00Z",
          },
        },
        runtime: {
          task_id: "arb-feedback-task",
          status: "completed",
          current_stage: "report",
          needs_human_review: false,
          updated_at_unix: 1775642700,
        },
      },
    });
  });

  await page.goto("/arbitration?task=arb-feedback-task");

  await expect(
    page.getByText("请确认付款节点是否与验收节点逐项绑定。"),
  ).toBeVisible();

  await page.getByTestId("human-review-arbitration-feedback").click();
  await page
    .locator(".el-select-dropdown:visible")
    .last()
    .getByText("判断有误", { exact: true })
    .click();

  const submitPromise = page.waitForResponse((response) => {
    return (
      response.request().method() === "POST" &&
      response.url().endsWith("/v1/reviews/arb-feedback-task/resume")
    );
  });

  await page.getByTestId("human-review-submit").click();
  await submitPromise;

  expect(submittedPayload).toMatchObject({
    reviewer: "法务负责人",
    action: "needs_changes",
    arbitration_feedback: "wrong",
  });
  await expect(page.getByText("仲裁判断：判断有误")).toBeVisible();
});
