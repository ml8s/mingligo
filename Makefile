GO ?= go
IMAGE_REGISTRY ?= mingligo-local
IMAGE_TAG ?= local
GOLANGCI_LINT ?= golangci-lint
NODE_BIN := $(HOME)/.nvm/versions/node/v$(shell cat .nvmrc)/bin
NPM_FROM_PATH := $(shell command -v npm 2>/dev/null)
NPM_FALLBACK := $(NODE_BIN)/npm
NPM ?= $(if $(NPM_FROM_PATH),$(NPM_FROM_PATH),$(NPM_FALLBACK))
NPM_BIN_DIR := $(if $(NPM_FROM_PATH),$(dir $(NPM_FROM_PATH)),$(NODE_BIN))
export PATH := $(NPM_BIN_DIR):$(PATH)
GIT_COMMIT ?= $(shell git rev-parse HEAD 2>/dev/null || echo unknown)
GIT_SHA ?= $(shell git rev-parse --short=12 HEAD 2>/dev/null || echo unknown)
BUILD_TIME ?= $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
# A stale host GOROOT must never override the toolchain selected from go.mod.
unexport GOROOT
GOROOT := $(shell env -u GOROOT go env GOROOT)
export GOROOT

.PHONY: help build contract test vet fmt fmt-check lint security-go race cover bench check gate docs-lint image-api smoke-api boundary

help:
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(firstword $(MAKEFILE_LIST)) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

build: ## Compile the library and API service
	$(GO) build ./...

contract: ## Regenerate and verify the OpenAPI contract
	$(GO) run ./examples/mingligo-api/cmd/gen_openapi
	$(GO) test ./examples/mingligo-api -run "TestOpenAPIMatchesCode|TestAllOutputSchemasResolveForValidation"

test: ## Run all tests
	$(GO) test -count=1 ./...

race: ## Run all tests with the race detector
	$(GO) test -race -count=1 ./...

cover: ## Run all tests with coverage summary
	$(GO) test -cover -count=1 ./...

bench: ## Run all benchmarks
	$(GO) test -bench=. -benchmem -run='^$$' ./pkg/...

boundary: ## Reject fact-core transport dependencies and MCP SDK imports
	@$(GO) test ./pkg -run TestFactCoreDoesNotImportAdapters -count=1
	@$(GO) test ./examples/mingligo-api -run "TestDomainCoreHasNoTransportDependencies|TestContractOwnershipStaysInAPI|TestNoMCPSDKImports" -count=1

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## Format Go sources
	$(GO) fmt ./...

fmt-check: ## Reject unformatted Go sources without rewriting them
	@files="$$(gofmt -l .)"; \
	if [ -n "$$files" ]; then \
		echo "unformatted Go sources:"; \
		echo "$$files"; \
		exit 1; \
	fi

lint: ## Run golangci-lint
	$(GOLANGCI_LINT) run ./...

security-go: ## Run the Go vulnerability scanner
	$(GO) run golang.org/x/vuln/cmd/govulncheck@latest ./...

check: docs-lint fmt-check lint vet boundary ## Static checks: docs, format, lint, vet, and fact-core boundary

docs-lint: ## Run Markdown style checks
	$(NPM) run lint:docs

gate: check test build ## Full source gate: static checks, tests, and binary build

image-api: ## Build the mingligo-api image
	docker build -f examples/mingligo-api/deploy/Dockerfile \
		--build-arg GOPROXY=$(GOPROXY) \
		--build-arg GIT_SHA=$(GIT_SHA) \
		--build-arg COMMIT=$(GIT_COMMIT) \
		--build-arg BUILD_TIME=$(BUILD_TIME) \
		-t $(IMAGE_REGISTRY)/mingligo-api:$(IMAGE_TAG) .

smoke-api: image-api ## Smoke the mingligo-api image
	IMAGE_TAG=$(IMAGE_TAG) IMAGE_REGISTRY=$(IMAGE_REGISTRY) \
		examples/mingligo-api/deploy/smoke-api.sh
