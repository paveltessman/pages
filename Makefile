.DEFAULT_GOAL := help

.PHONY: help run generate test check-no-lint lint check

.PHONY: help
help: ## List available targets
	@awk -F ':.*## ' '/^[a-z-]+:.*## / {printf "  %-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: run
run: ## Start Pages locally
	go run . $(ARGS)

.PHONY: generate
generate: ## Regenerate SQL query bindings
	sqlc generate

.PHONY: test
test: ## Run Go tests
	go test ./...

.PHONY: check-no-lint
check-no-lint: test ## Run tests, check module files and run vet
	go mod tidy -diff
	go vet ./...

.PHONY: lint
lint: ## Run golangci-lint
	golangci-lint run

.PHONY: check
check: check-no-lint lint ## Run all checks
