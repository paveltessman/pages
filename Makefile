.DEFAULT_GOAL := help

TEMPL ?= go run github.com/a-h/templ/cmd/templ@v0.3.1020

.PHONY: help run dev-build build generate frontend test check-no-lint lint check

help: ## List available targets
	@awk -F ':.*## ' '/^[a-zA-Z_-]+:.*## / {printf "  %-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

web/node_modules/.package-lock.json: web/package.json web/package-lock.json
	npm --prefix web ci

frontend: web/node_modules/.package-lock.json ## Type-check and build embedded assets
	npm --prefix web run typecheck
	npm --prefix web run build

run: ## Start Pages locally and restart on source changes
	go run github.com/air-verse/air@v1.63.1 -c .air.toml -- $(ARGS)

dev-build:
	$(TEMPL) generate
	$(MAKE) frontend
	go build -o .air/pages .

build: frontend ## Build a standalone binary
	go build .

generate: ## Regenerate SQL bindings and templ components
	sqlc generate
	$(TEMPL) generate

test: frontend ## Run Go tests
	go test ./...

check-no-lint: test ## Run tests, check module files and run vet
	go mod tidy -diff
	go vet ./...
	go build -o /dev/null .

lint: frontend ## Run golangci-lint
	golangci-lint run

check: check-no-lint lint ## Run all checks

.PHONY: browser-test
browser-test: build ## Test publishing and public navigation in Chromium
	npm --prefix web run playwright -- test
