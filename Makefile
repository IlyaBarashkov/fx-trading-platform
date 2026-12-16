# Every target runs over all Go modules of the workspace (see go.work).
MODULES := $(shell go work edit -json | sed -n 's/.*"DiskPath": "\.\/\(.*\)".*/\1/p')
GOLANGCI_LINT ?= golangci-lint
BIN_DIR := bin

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -hE '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  \033[36m%-10s\033[0m %s\n", $$1, $$2}'

.PHONY: modules
modules: ## List workspace modules
	@printf '%s\n' $(MODULES)

.PHONY: fmt
fmt: ## Format code (gofmt + goimports via golangci-lint)
	@for m in $(MODULES); do (cd $$m && $(GOLANGCI_LINT) fmt ./...) || exit 1; done

.PHONY: lint
lint: ## Run golangci-lint on every module
	@for m in $(MODULES); do echo "==> lint $$m"; (cd $$m && $(GOLANGCI_LINT) run ./...) || exit 1; done

.PHONY: test
test: ## Run unit tests with the race detector
	@for m in $(MODULES); do echo "==> test $$m"; go test -race -count=1 ./$$m/... || exit 1; done

.PHONY: cover
cover: ## Run tests and write a coverage profile per module
	@mkdir -p coverage
	@for m in $(MODULES); do go test -race -covermode=atomic -coverprofile=coverage/$$(echo $$m | tr / _).out ./$$m/... || exit 1; done

.PHONY: build
build: ## Build every service and tool binary into ./bin
	@mkdir -p $(BIN_DIR)
	@for d in services/*/cmd/* tools/*/cmd/*; do echo "==> build $$d"; go build -trimpath -o $(BIN_DIR)/$$(basename $$d) ./$$d || exit 1; done

.PHONY: tidy
tidy: ## go mod tidy in every module and sync the workspace
	@for m in $(MODULES); do (cd $$m && go mod tidy) || exit 1; done
	@go work sync

.PHONY: check
check: lint test build ## Everything CI runs

.PHONY: clean
clean: ## Remove build artifacts
	rm -rf $(BIN_DIR) coverage
