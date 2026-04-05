# HTTP Examples

These examples assume:

```bash
export BASE_URL=http://127.0.0.1:8080
export ACCESS_TOKEN=replace-with-access-token
```

If the service is running without a configured Bearer Token, you can skip `ACCESS_TOKEN`. For backward compatibility, `ADMIN_TOKEN` is still accepted by the scripts.

Run the service first:

```bash
export AEGIS_AUTH_DISABLED=true
go run ./cmd/aegis-api
```

If you already configured `AEGIS_BEARER_TOKEN` or `AEGIS_AUTH_CONFIG_FILE`, you can omit `AEGIS_AUTH_DISABLED=true`.

Available examples:

- `01-health.sh`
- `02-create-review-json.sh`
- `03-create-review-upload.sh`
- `04-list-reviews.sh`
- `05-get-report.sh`
- `06-admin-overview.sh`
- `07-knowledge-list.sh`
- `08-get-runtime.sh`
- `09-create-high-risk-json.sh`
- `10-resume-review.sh`
- `11-human-review-roundtrip.sh`
- `12-runtime-dashboard-view.sh`
- `13-capture-demo-artifacts.sh`
- `14-package-demo-bundle.sh`
- `15-validate-demo-bundle.sh`

Recommended human-review flow:

1. Run `09-create-high-risk-json.sh` to create a task that should enter the human review queue.
2. Run `08-get-runtime.sh <task_id>` to confirm `resume_action` is `submit_human_review`.
3. Run `10-resume-review.sh <task_id>` to submit a human decision.
4. Run `05-get-report.sh <task_id>` to view the final report.

If you want one command for the whole flow, run `11-human-review-roundtrip.sh`.

`11-human-review-roundtrip.sh` requires `jq` to extract `task_id` and runtime fields from JSON responses.
`12-runtime-dashboard-view.sh` also requires `jq` and gives a compact queue-style view of recent tasks and tasks waiting for human review.
`13-capture-demo-artifacts.sh` requires `jq` and saves a complete demo bundle under `./tmp/demo-artifacts-<timestamp>/`.
`14-package-demo-bundle.sh` organizes a captured artifact directory into a reusable `demo-bundle/` structure.
`15-validate-demo-bundle.sh` checks that a packaged bundle contains the required files and a valid manifest.

Expected checkpoints in the verified flow:

- After `09-create-high-risk-json.sh`, the task should return `status=awaiting_human_review`, `current_stage=human_review`, and `runtime.resume_action=submit_human_review`.
- After `10-resume-review.sh`, the task should return `status=completed`, `current_stage=report`, and an updated final report with the human decision applied.
