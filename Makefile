# Earlybird task runner. One entry point for every component, locally and in CI.
# Each component (pipeline/, worker/, web/, agent/) adds its own targets as it is built;
# `lint` and `test` aggregate them. Run `make help` to list targets.

.DEFAULT_GOAL := help
SHELL := /bin/bash

GO_DIR := pipeline
AGENT_DIR := agent
# --locked: fail if uv.lock is out of date instead of silently re-resolving it.
UV := uv run --locked

.PHONY: help setup lint test fmt lint-go test-go build-go fmt-go lint-ts fmt-ts lint-worker test-worker dev-worker build lint-web test-web build-web dev-web lint-agent test-agent fmt-agent lint-data

help: ## List available targets
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

# ---- Aggregates ------------------------------------------------------------

setup: ## Install dependencies (pnpm workspace, agent venv; Go fetches modules on demand)
	pnpm install
	cd $(AGENT_DIR) && uv sync --locked

lint: lint-go lint-ts lint-worker lint-web lint-agent lint-data ## Lint every component (and data/)

test: test-go test-worker test-web test-agent ## Test every component

build: build-go build-web ## Build every deployable artifact

fmt: fmt-go fmt-ts fmt-agent ## Auto-format every component

# ---- Go pipeline -------------------------------------------------------------

lint-go: ## Go: gofmt check, go vet, staticcheck
	@cd $(GO_DIR) && unformatted="$$(gofmt -l .)" && \
		if [ -n "$$unformatted" ]; then echo "gofmt needed (run 'make fmt'):"; echo "$$unformatted"; exit 1; fi
	cd $(GO_DIR) && go vet ./...
	cd $(GO_DIR) && go tool staticcheck ./...

test-go: ## Go: unit tests with the race detector
	cd $(GO_DIR) && go test -race ./...

build-go: ## Go: build the earlybird binary into pipeline/bin/
	cd $(GO_DIR) && go build -o bin/earlybird ./cmd/earlybird

fmt-go: ## Go: format all Go files in place
	cd $(GO_DIR) && gofmt -w .

# ---- Data files (validated by the Go CLI) -----------------------------------

lint-data: build-go ## Data: validate data/companies.yaml (schema, duplicates)
	$(GO_DIR)/bin/earlybird validate-companies -file data/companies.yaml

# ---- TypeScript (shared by worker/ and web/) ---------------------------------

lint-ts: ## TS: Prettier check + ESLint across the pnpm workspace
	pnpm exec prettier --check .
	pnpm exec eslint .

fmt-ts: ## TS: format with Prettier in place
	pnpm exec prettier --write .

# ---- Cloudflare Worker ---------------------------------------------------------

lint-worker: ## Worker: TypeScript type check (tsc --noEmit)
	pnpm --filter @earlybird/worker typecheck

test-worker: ## Worker: Vitest inside the Workers runtime (workerd)
	pnpm --filter @earlybird/worker test

dev-worker: ## Worker: local dev server (wrangler dev)
	pnpm --filter @earlybird/worker dev

# ---- Web app (React + Vite) ----------------------------------------------------

lint-web: ## Web: TypeScript type check (tsc --noEmit)
	pnpm --filter @earlybird/web typecheck

test-web: ## Web: component tests (Vitest + jsdom)
	pnpm --filter @earlybird/web test

build-web: ## Web: production build into web/dist/
	pnpm --filter @earlybird/web build

dev-web: ## Web: Vite dev server with hot reload
	pnpm --filter @earlybird/web dev

# ---- Onboarding agent (Python, uv) ---------------------------------------------

lint-agent: ## Agent: ruff lint + format check
	cd $(AGENT_DIR) && $(UV) ruff check .
	cd $(AGENT_DIR) && $(UV) ruff format --check .

test-agent: ## Agent: pytest
	cd $(AGENT_DIR) && $(UV) pytest

fmt-agent: ## Agent: ruff autofix + format in place
	cd $(AGENT_DIR) && $(UV) ruff check --fix .
	cd $(AGENT_DIR) && $(UV) ruff format .
