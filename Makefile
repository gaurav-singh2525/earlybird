# Earlybird task runner. One entry point for every component, locally and in CI.
# Each component (pipeline/, worker/, web/, agent/) adds its own targets as it is built;
# `lint` and `test` aggregate them. Run `make help` to list targets.

.DEFAULT_GOAL := help
SHELL := /bin/bash

GO_DIR := pipeline

.PHONY: help lint test fmt lint-go test-go build-go fmt-go

help: ## List available targets
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

# ---- Aggregates ------------------------------------------------------------

lint: lint-go ## Lint every component

test: test-go ## Test every component

fmt: fmt-go ## Auto-format every component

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
