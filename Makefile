.PHONY: help dev down restart logs test test-backend test-frontend check coverage build build-amd64 build-arm64 build-all version bump-patch bump-minor bump-major set-version

COMPOSE_DEV := docker compose -f docker-compose.dev.yaml
COMPOSE_BUILDER := docker compose -f docker-compose.builder.yaml
UID := $(shell id -u)
GID := $(shell id -g)

help: ## Show available commands
	@echo "Asterisk DialLog — Available Make Targets:"
	@echo ""
	@grep -E '^[a-zA-Z0-9_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

# --- Development ---

dev: ## Start development environment (MySQL, Go Air, Svelte Vite, phpMyAdmin)
	$(COMPOSE_DEV) up --build -d

down: ## Stop development environment
	$(COMPOSE_DEV) down

restart: down dev ## Restart development environment

logs: ## Follow development container logs
	$(COMPOSE_DEV) logs -f

reload-mock: ## Reload mock/data_mocked.sql into running MySQL dev container
	docker exec -i diallog_db mariadb -uasterisk -pasterisk ats < mock/data_mocked.sql
	@echo "Reloaded mock/data_mocked.sql into diallog_db"

# --- Quality & Testing (Isolated in Docker) ---

test: test-backend test-frontend ## Run all backend and frontend checks and tests

test-backend: ## Run Go unit tests in Docker
	docker run --rm -u "$(UID):$(GID)" -e HOME=/tmp -e GOCACHE=/tmp/go-cache -e GOPATH=/tmp/go -v "$(PWD)/backend":/app -w /app golang:1.26-alpine go test -v ./...

check: ## Run SvelteKit sync and svelte-check in Docker
	docker run --rm -v "$(PWD)":/app -w /app/frontend node:22-alpine sh -c "npm run check && chown -R $(UID):$(GID) .svelte-kit"

test-frontend: ## Run frontend type checks and Vitest unit tests in Docker
	docker run --rm -v "$(PWD)":/app -w /app/frontend node:22-alpine sh -c "npm run ci && chown -R $(UID):$(GID) .svelte-kit"

coverage: ## Run frontend coverage in Docker and update README badge
	docker run --rm -v "$(PWD)":/app -w /app/frontend node:22-alpine sh -c "npm run coverage && chown -R $(UID):$(GID) coverage .svelte-kit"
	@PCT=$$(python3 -c "import json; print(int(json.load(open('frontend/coverage/coverage-summary.json'))['total']['lines']['pct']))"); \
	sed -i -E "s|!\[Coverage\]\(https://img\.shields\.io/badge/Coverage-[0-9]*%25-yellow\.svg\)|![Coverage](https://img.shields.io/badge/Coverage-$${PCT}%25-yellow.svg)|g" README.md; \
	echo "Updated README coverage badge to $${PCT}%"

# --- Production Single-Binary Builds ---

build: build-amd64 ## Build production single binary for amd64 (alias for build-amd64)

build-amd64: ## Compile standalone Linux amd64 single binary via Docker builder
	GOARCH=amd64 $(COMPOSE_BUILDER) build
	@docker rm -f diallog-extract-amd64 >/dev/null 2>&1 || true
	docker create --name diallog-extract-amd64 asterisk-diallog-builder
	docker cp diallog-extract-amd64:/app/asterisk-diallog-amd64-app ./asterisk-diallog-amd64-app
	docker rm diallog-extract-amd64
	chmod +x ./asterisk-diallog-amd64-app
	@echo "Built ./asterisk-diallog-amd64-app"

build-arm64: ## Compile standalone Linux arm64 single binary via Docker builder
	GOARCH=arm64 $(COMPOSE_BUILDER) build
	@docker rm -f diallog-extract-arm64 >/dev/null 2>&1 || true
	docker create --name diallog-extract-arm64 asterisk-diallog-builder
	docker cp diallog-extract-arm64:/app/asterisk-diallog-arm64-app ./asterisk-diallog-arm64-app
	docker rm diallog-extract-arm64
	chmod +x ./asterisk-diallog-arm64-app
	@echo "Built ./asterisk-diallog-arm64-app"

build-all: build-amd64 build-arm64 ## Build both amd64 and arm64 standalone binaries

# --- Versioning ---

version: ## Print current project version
	@python3 -c "import json; print(json.load(open('frontend/package.json'))['version'])"

bump-patch: ## Bump patch version (x.y.Z) across frontend and backend
	@bash ./scripts/bump-version.sh patch

bump-minor: ## Bump minor version (x.Y.0) across frontend and backend
	@bash ./scripts/bump-version.sh minor

bump-major: ## Bump major version (X.0.0) across frontend and backend
	@bash ./scripts/bump-version.sh major

set-version: ## Set explicit version: make set-version V=1.9.0
	@test -n "$(V)" || (echo "Usage: make set-version V=x.y.z" >&2 && exit 1)
	@bash ./scripts/bump-version.sh "$(V)"

