# Backend-only targets. The repository root Makefile wraps these along with
# the Docker Compose stack — start there if you just want to run JJE.

.PHONY: help proto build tidy vet fmt test test-unit test-integration test-all test-coverage clean \
        migrate \
        run-auth run-agent run-test-svc run-eval run-judge run-result run-worker run-gateway \
        dev dev-all \
        frontend-install frontend-dev frontend-build frontend-typecheck

# ── Variables ─────────────────────────────────────────────
PROTO_DIR    := proto
GO_MODULE    := github.com/soorimess/JJE
SERVICES     := auth-service agent-service test-service evaluation-service judge-service result-service eval-worker api-gateway
FRONTEND_DIR := ../frontend

# ── Help ──────────────────────────────────────────────────
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-24s\033[0m %s\n", $$1, $$2}'

# ── Database ──────────────────────────────────────────────
migrate: ## Re-apply all SQL migrations to the running Postgres container
	@for f in scripts/migrations/*.sql; do \
		echo "Applying $$f..."; \
		docker exec -i jje-postgres psql -U jje -d jje_platform < "$$f"; \
	done
	@echo "Migrations complete."

# ── Protobuf ──────────────────────────────────────────────
proto: ## Generate Go code from proto files
	@for dir in $(PROTO_DIR)/*/; do \
		echo "Generating $$dir..."; \
		protoc \
			--proto_path=$(PROTO_DIR) \
			--go_out=. --go_opt=module=$(GO_MODULE) \
			--go-grpc_out=. --go-grpc_opt=module=$(GO_MODULE) \
			$$dir*.proto; \
	done
	@echo "Proto generation complete."

# ── Testing ───────────────────────────────────────────────
test: ## Run all unit tests (excludes integration)
	go test $$(go list ./... | grep -v /tests/integration) -count=1

test-unit: ## Run unit tests only (no infra needed)
	go test ./pkg/... ./services/auth-service/internal/... ./services/test-service/internal/... ./services/judge-service/internal/... -v -count=1

test-integration: ## Run integration tests (requires all services running)
	go test ./tests/integration/ -v -count=1 -timeout=120s

test-coverage: ## Run unit tests with coverage report
	go test ./pkg/... ./services/auth-service/internal/... ./services/test-service/internal/... ./services/judge-service/internal/... -coverprofile=coverage.out -count=1
	go tool cover -func=coverage.out
	@echo ""
	@echo "HTML report: go tool cover -html=coverage.out -o coverage.html"

test-all: ## Run every test including integration (requires all services running)
	go test ./... -count=1 -timeout=120s

# ── Go ────────────────────────────────────────────────────
tidy: ## Run go mod tidy
	go mod tidy

vet: ## Run go vet
	go vet ./...

fmt: ## Format all Go sources
	gofmt -w $$(find . -name '*.go')

build: ## Build all backend services into bin/
	@for svc in $(SERVICES); do \
		echo "Building $$svc..."; \
		go build -o bin/$$svc ./services/$$svc/cmd/; \
	done
	@echo "All services built."

# ── Individual Services (gow for auto-reload) ─────────────
run-auth: ## Run auth-service with auto-reload
	gow run ./services/auth-service/cmd/

run-agent: ## Run agent-service with auto-reload
	gow run ./services/agent-service/cmd/

run-test-svc: ## Run test-service with auto-reload
	gow run ./services/test-service/cmd/

run-eval: ## Run evaluation-service with auto-reload
	gow run ./services/evaluation-service/cmd/

run-judge: ## Run judge-service with auto-reload
	gow run ./services/judge-service/cmd/

run-result: ## Run result-service with auto-reload
	gow run ./services/result-service/cmd/

run-worker: ## Run eval-worker with auto-reload
	gow run ./services/eval-worker/cmd/

run-gateway: ## Run api-gateway with auto-reload
	gow run ./services/api-gateway/cmd/

dev: ## Run all backend services in parallel with auto-reload
	$(MAKE) -j 8 run-auth run-agent run-test-svc run-eval run-judge run-result run-worker run-gateway

# ── Frontend ──────────────────────────────────────────────
frontend-install: ## Install frontend dependencies
	cd $(FRONTEND_DIR) && npm install

frontend-dev: ## Start frontend dev server (port 4200)
	cd $(FRONTEND_DIR) && npm run dev

frontend-build: ## Build frontend for production
	cd $(FRONTEND_DIR) && npm run build:prod

frontend-typecheck: ## Type-check frontend without emitting
	cd $(FRONTEND_DIR) && npx tsc --noEmit

# ── Full-Stack Development ────────────────────────────────
dev-all: ## Run all backend services + frontend dev server
	$(MAKE) -j 9 run-auth run-agent run-test-svc run-eval run-judge run-result run-worker run-gateway frontend-dev

# ── Cleanup ───────────────────────────────────────────────
clean: ## Remove built binaries, coverage output, and frontend dist
	rm -rf bin/ coverage.out coverage.html
	rm -rf $(FRONTEND_DIR)/dist
