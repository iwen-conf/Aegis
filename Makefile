.PHONY: help run test fmt build docker-build compose-up compose-down compose-logs health example-json example-upload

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
