.PHONY: help run test fmt build docker-build compose-up compose-down compose-logs health example-json example-upload example-high-risk example-runtime example-human-review example-dashboard example-demo-artifacts example-package-demo example-validate-demo submit-helper stage-audit web-install web-dev web-build

BASE_URL ?= http://127.0.0.1:8080

help:
	@echo "Available targets:"
	@echo "  make run            - run the API with local defaults"
	@echo "  make test           - run go test ./..."
	@echo "  make fmt            - format Go files"
	@echo "  make build          - build ./cmd/aegis-api"
	@echo "  make docker-build   - build the Docker image"
	@echo "  make compose-up     - start api/postgres/redis with docker compose"
	@echo "  make compose-down   - stop docker compose services"
	@echo "  make compose-logs   - follow docker compose logs"
	@echo "  make health         - call /healthz"
	@echo "  make example-json   - run the JSON create-review example"
	@echo "  make example-upload - run the upload create-review example"
	@echo "  make example-high-risk - create a high-risk review task example"
	@echo "  make example-runtime - query runtime for TASK_ID=<task_id>"
	@echo "  make example-human-review - run the full high-risk human-review roundtrip"
	@echo "  make example-dashboard - view recent tasks and waiting human-review items"
	@echo "  make example-demo-artifacts - capture a full human-review demo artifact bundle"
	@echo "  make example-package-demo - package demo artifacts into a reusable bundle"
	@echo "  make example-validate-demo - validate a packaged demo bundle"
	@echo "  make submit-helper - print the recommended v0.1.4 submission path"
	@echo "  make stage-audit   - map current worktree changes to the recommended commit groups"
	@echo "  make web-install   - install frontend dependencies under web/"
	@echo "  make web-dev       - start the Vue frontend"
	@echo "  make web-build     - build the Vue frontend"

run:
	go run ./cmd/aegis-api

test:
	go test ./...

fmt:
	gofmt -w $$(find cmd internal -name '*.go' | sort)

build:
	go build ./cmd/aegis-api

docker-build:
	docker build -t aegis-api:local .

compose-up:
	docker compose up --build

compose-down:
	docker compose down

compose-logs:
	docker compose logs -f

health:
	curl -s "$(BASE_URL)/healthz"

example-json:
	./examples/http/02-create-review-json.sh

example-upload:
	./examples/http/03-create-review-upload.sh ./examples/http/sample.txt

example-high-risk:
	./examples/http/09-create-high-risk-json.sh

example-runtime:
	@if [ -z "$(TASK_ID)" ]; then echo "usage: make example-runtime TASK_ID=<task_id>"; exit 1; fi
	./examples/http/08-get-runtime.sh "$(TASK_ID)"

example-human-review:
	./examples/http/11-human-review-roundtrip.sh

example-dashboard:
	./examples/http/12-runtime-dashboard-view.sh

example-demo-artifacts:
	./examples/http/13-capture-demo-artifacts.sh

example-package-demo:
	./examples/http/14-package-demo-bundle.sh

example-validate-demo:
	@if [ -z "$(BUNDLE_DIR)" ]; then ./examples/http/15-validate-demo-bundle.sh; else ./examples/http/15-validate-demo-bundle.sh "$(BUNDLE_DIR)"; fi

submit-helper:
	./scripts/v0.1.4-submit-helper.sh

stage-audit:
	./scripts/v0.1.4-stage-audit.sh

web-install:
	cd web && npm install

web-dev:
	cd web && npm run dev

web-build:
	cd web && npm run build
