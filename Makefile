MAKEFLAGS += --no-print-directory

.DEFAULT_GOAL := help

.PHONY: build clean fmt fmt-check help lint quality test

help: ## Show available targets
	@echo "mmpzify - Available targets"
	@echo ""
	@grep -hE '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) \
		| sort \
		| awk 'BEGIN {FS = ":.*## "} {printf "  %-15s %s\n", $$1, $$2}'

build: ## Build bin/mmpzify
	@./.make/build.sh

test: ## Run Go tests
	@./.make/test.sh

lint: ## Run go vet
	@./.make/lint.sh

fmt: ## Format Go sources
	@./.make/fmt.sh

fmt-check: ## Fail if gofmt reports an unformatted Go file
	@./.make/fmt-check.sh

quality: ## Run formatting, vet, and tests
	@./.make/quality.sh

clean: ## Remove build and test artifacts
	@./.make/clean.sh
