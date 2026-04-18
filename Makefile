.PHONY: fmt-check test openapi-check build docker-build smoke ci

fmt-check:
	@test -z "$$(gofmt -l .)" || (echo "Unformatted files:" && gofmt -l . && exit 1)

test:
	go test ./...

openapi-check:
	@command -v jq >/dev/null 2>&1 || (echo "jq is required but not installed" && exit 1)
	jq empty internal/transport/http/docs/openapi.json

build:
	go build -o /tmp/taskservice-ci ./cmd/api

docker-build:
	docker build .

smoke:
	@set -e; \
	trap 'docker compose down -v' EXIT; \
	docker compose down -v; \
	docker compose up --build -d; \
	echo "Waiting for app..."; \
	for i in $$(seq 1 30); do \
		if curl -fsS http://localhost:8080/swagger/openapi.json >/dev/null 2>&1; then \
			break; \
		fi; \
		if [ "$$i" = "30" ]; then \
			echo "App did not become ready in time"; \
			exit 1; \
		fi; \
		sleep 2; \
	done; \
	curl -fsS http://localhost:8080/swagger/openapi.json >/dev/null && echo "OK: /swagger/openapi.json"; \
	curl -fsS http://localhost:8080/api/v1/tasks >/dev/null && echo "OK: /api/v1/tasks"

ci:
	make fmt-check
	make test
	make openapi-check
	make build
