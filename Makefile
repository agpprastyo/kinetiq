.PHONY: dev infra-up infra-down clean test lint

infra-up:
	docker compose up -d

infra-down:
	docker compose down

dev: infra-up
	@echo "Local infrastructure running. Postgres: 5432, Redis: 6379"

MIGRATE_CMD = export PATH=$$PATH:$$(go env GOPATH)/bin && migrate -path migrations/app -database "postgres://streampulse:streampulse@localhost:5432/streampulse?sslmode=disable"
SQLC_CMD = export PATH=$$PATH:$$(go env GOPATH)/bin && sqlc
SWAG_CMD = export PATH=$$PATH:$$(go env GOPATH)/bin && swag

migrate-up:
	@$(MIGRATE_CMD) up

migrate-down:
	@$(MIGRATE_CMD) down 1

generate:
	@echo "Generating sqlc queries..."
	@$(SQLC_CMD) generate
	@echo "Generating swagger docs..."
	@cd apps/api && $(SWAG_CMD) init -g internal/app/app.go -o docs/swagger

test: test-unit test-component

test-unit:
	@echo "Running Unit Tests..."
	@cd apps/api && go test -v ./internal/...

test-component:
	@echo "Running Component & Integration Tests..."
	@cd apps/auth && bun test
	@cd apps/api && go test -v ./tests/...

test-coverage:
	@echo "Checking test coverage..."
	@bash scripts/check-coverage.sh

test-clean-install:
	@bash scripts/verify-clean-install.sh

loadtest-seed:
	@bash loadtest/setup-seed.sh

loadtest-smoke:
	@VUS=10 DURATION=30s bash loadtest/run-k6.sh ingest

loadtest:
	@bash loadtest/run-k6.sh ingest
	@bash loadtest/run-k6.sh analytics
	@bash loadtest/run-k6.sh mixed

benchmark: loadtest-seed
	@echo "Running Ingestion Benchmark (10 VUs smoke)..."
	@VUS=10 DURATION=30s bash loadtest/run-k6.sh ingest
	@echo "Running Analytics Benchmark (Warm Cache)..."
	@MODE=warm VUS=10 DURATION=30s bash loadtest/run-k6.sh analytics
	@echo "Running Analytics Benchmark (Cold Cache)..."
	@MODE=cold VUS=10 DURATION=30s bash loadtest/run-k6.sh analytics
	@echo "Running Mixed Traffic Benchmark (10 VUs)..."
	@VUS=10 DURATION=30s bash loadtest/run-k6.sh mixed

lint:
	@echo "Running linters..."
	@cd apps/api && go vet ./...
	@cd apps/api && test -z "$$(gofmt -l .)" || (echo "Unformatted Go files found:" && gofmt -l . && exit 1)
	@echo "Go lint passed."
	@echo "Running Auth TypeScript typecheck..."
	@cd apps/auth && bunx tsc --noEmit
	@echo "TypeScript typecheck passed."
	@echo "Running Web SvelteKit check & build..."
	@cd apps/web && bun run check && bun run build
	@echo "Web check passed."

clean:
	docker compose down -v

