# go-crazy-tools Makefile
# Copyright 2024 The go-crazy-tools Authors
# Licensed under the Apache License, Version 2.0

.DEFAULT_GOAL := help

MODULE := github.com/sachin-chand-tc/go-crazy-tools
GOBIN  ?= $(shell go env GOPATH)/bin

# ──────────────────────────────────────────────────────────────────────────────
# Help
# ──────────────────────────────────────────────────────────────────────────────
.PHONY: help
help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-22s\033[0m %s\n", $$1, $$2}'

# ──────────────────────────────────────────────────────────────────────────────
# Build
# ──────────────────────────────────────────────────────────────────────────────
.PHONY: build
build: ## Build all packages
	go build ./...

.PHONY: vet
vet: ## Run go vet on all packages
	go vet ./...

# ──────────────────────────────────────────────────────────────────────────────
# Test
# ──────────────────────────────────────────────────────────────────────────────
.PHONY: test
test: ## Run all tests with race detector
	go test -race -count=1 ./...

.PHONY: test-cover
test-cover: ## Run tests and generate HTML coverage report
	go test -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

.PHONY: test-short
test-short: ## Run short tests only
	go test -short ./...

# ──────────────────────────────────────────────────────────────────────────────
# Lint & Format
# ──────────────────────────────────────────────────────────────────────────────
.PHONY: lint
lint: ## Run golangci-lint
	@which golangci-lint > /dev/null 2>&1 || (echo "Installing golangci-lint..." && \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest)
	golangci-lint run ./...

.PHONY: fmt
fmt: ## Format all Go source files
	gofmt -w -s .
	@which goimports > /dev/null 2>&1 || go install golang.org/x/tools/cmd/goimports@latest
	goimports -w .

.PHONY: tidy
tidy: ## Tidy and verify go module dependencies
	go mod tidy
	go mod verify

# ──────────────────────────────────────────────────────────────────────────────
# Examples
# ──────────────────────────────────────────────────────────────────────────────
.PHONY: run-example-basic
run-example-basic: ## Run the basic usage example
	go run ./examples/basic/

.PHONY: run-example-middleware
run-example-middleware: ## Run the middleware chain example
	go run ./examples/middleware/

.PHONY: run-example-plugin
run-example-plugin: ## Run the plugin system example
	go run ./examples/plugin/

# ──────────────────────────────────────────────────────────────────────────────
# Code Generation
# ──────────────────────────────────────────────────────────────────────────────
.PHONY: generate
generate: ## Run go generate across all packages
	go generate ./...

# ──────────────────────────────────────────────────────────────────────────────
# Docs
# ──────────────────────────────────────────────────────────────────────────────
.PHONY: docs
docs: ## Serve godoc locally on :6060
	@which godoc > /dev/null 2>&1 || go install golang.org/x/tools/cmd/godoc@latest
	godoc -http=:6060

# ──────────────────────────────────────────────────────────────────────────────
# CI helpers
# ──────────────────────────────────────────────────────────────────────────────
.PHONY: ci
ci: tidy vet lint test ## Run the full CI pipeline locally

.PHONY: clean
clean: ## Remove generated artifacts
	rm -f coverage.out coverage.html
	go clean -cache
