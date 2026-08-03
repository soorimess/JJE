.PHONY: help up down clean logs ps infra-up infra-down infra-clean migrate \
        dev dev-all build test test-unit test-integration test-coverage \
        proto tidy vet fmt docker-build \
        frontend-install frontend-dev frontend-build frontend-typecheck

BACKEND_DIR  := backend
FRONTEND_DIR := frontend
COMPOSE      := docker compose -f docker-compose.yml
COMPOSE_INFRA := docker compose -f docker-compose.infra.yml
IMAGE_TAG    ?= latest

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-22s\033[0m %s\n", $$1, $$2}'

# ── Full stack (Docker) ───────────────────────────────────
up: ## Build and start everything (frontend :3000, API :8080)
	$(COMPOSE) up -d --build

down: ## Stop everything
	$(COMPOSE) down

clean: ## Stop everything and delete volumes
	$(COMPOSE) down -v

logs: ## Tail logs from all containers
	$(COMPOSE) logs -f

ps: ## Show container status
	$(COMPOSE) ps

docker-build: ## Build the backend and frontend images
	docker build -t jje-backend:$(IMAGE_TAG) $(BACKEND_DIR)
	docker build -t jje-frontend:$(IMAGE_TAG) $(FRONTEND_DIR)

# ── Infrastructure only (for native development) ──────────
infra-up: ## Start Postgres, NATS and MinIO
	$(COMPOSE_INFRA) up -d

infra-down: ## Stop infrastructure
	$(COMPOSE_INFRA) down

infra-clean: ## Stop infrastructure and delete volumes
	$(COMPOSE_INFRA) down -v

migrate: ## Re-apply SQL migrations to the running Postgres container
	@$(MAKE) -C $(BACKEND_DIR) migrate

# ── Backend (delegated) ───────────────────────────────────
dev: ## Run all 8 backend services with auto-reload
	@$(MAKE) -C $(BACKEND_DIR) dev

dev-all: ## Run all backend services plus the frontend dev server
	@$(MAKE) -C $(BACKEND_DIR) dev-all

build: ## Build all backend binaries into backend/bin/
	@$(MAKE) -C $(BACKEND_DIR) build

test: ## Run backend unit tests
	@$(MAKE) -C $(BACKEND_DIR) test

test-unit: ## Run backend unit tests (no infrastructure needed)
	@$(MAKE) -C $(BACKEND_DIR) test-unit

test-integration: ## Run integration tests (requires the stack to be running)
	@$(MAKE) -C $(BACKEND_DIR) test-integration

test-coverage: ## Run unit tests with a coverage report
	@$(MAKE) -C $(BACKEND_DIR) test-coverage

proto: ## Regenerate Go code from the .proto files
	@$(MAKE) -C $(BACKEND_DIR) proto

tidy: ## go mod tidy
	@$(MAKE) -C $(BACKEND_DIR) tidy

vet: ## go vet
	@$(MAKE) -C $(BACKEND_DIR) vet

fmt: ## gofmt the backend
	@$(MAKE) -C $(BACKEND_DIR) fmt

# ── Frontend (delegated) ──────────────────────────────────
frontend-install: ## Install frontend dependencies
	@$(MAKE) -C $(BACKEND_DIR) frontend-install

frontend-dev: ## Start the Vite dev server on :4200
	@$(MAKE) -C $(BACKEND_DIR) frontend-dev

frontend-build: ## Production build of the frontend
	@$(MAKE) -C $(BACKEND_DIR) frontend-build

frontend-typecheck: ## Type-check the frontend without emitting
	@$(MAKE) -C $(BACKEND_DIR) frontend-typecheck
