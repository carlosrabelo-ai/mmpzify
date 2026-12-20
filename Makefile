MAKEFLAGS += --no-print-directory

.DEFAULT_GOAL := help

.PHONY: build build-linux build-windows clean fmt fmt-check help install lint quality test uninstall

help: ## Show available targets
	@echo "mmpzify - Available targets"
	@echo ""
	@grep -hE '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) \
		| sort \
		| awk 'BEGIN {FS = ":.*## "} {printf "  %-15s %s\n", $$1, $$2}'

build: ## Build Linux and Windows executables
	@./.make/build.sh

build-linux: ## Build Linux amd64 executable bin/mmpzify
	@./.make/build-linux.sh

build-windows: ## Build Windows amd64 executable bin/mmpzify.exe
	@./.make/build-windows.sh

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

install: ## Install bin/mmpzify to ~/.local/bin
	@./.make/install.sh

uninstall: ## Remove installed binary from ~/.local/bin
	@./.make/uninstall.sh

clean: ## Remove build and test artifacts
	@./.make/clean.sh
