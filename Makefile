# Earlybird task runner. One entry point for every component, locally and in CI.
# Each component (pipeline/, worker/, web/, agent/) adds its own targets as it is built;
# `lint` and `test` aggregate them. Run `make help` to list targets.

.DEFAULT_GOAL := help
SHELL := /bin/bash

.PHONY: help lint test

help: ## List available targets
	@grep -hE '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-18s\033[0m %s\n", $$1, $$2}'

lint: ## Lint every component (components are added as they are built)
	@echo "lint: no components yet"

test: ## Test every component (components are added as they are built)
	@echo "test: no components yet"
