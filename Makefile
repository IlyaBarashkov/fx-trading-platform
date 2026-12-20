# Thin wrapper over the dotnet CLI so humans, agents and CI run the same commands.
SOLUTION := FxTrading.slnx
CONFIG ?= Release
BRIDGE := tools/notion-bridge
export DOTNET_CLI_TELEMETRY_OPTOUT := 1
export DOTNET_NOLOGO := 1
export TESTINGPLATFORM_TELEMETRY_OPTOUT := 1

.DEFAULT_GOAL := help

.PHONY: help
help: ## Show this help
	@grep -hE '^[a-zA-Z_-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*## "}; {printf "  \033[36m%-12s\033[0m %s\n", $$1, $$2}'

.PHONY: restore
restore: ## Restore NuGet packages
	dotnet restore $(SOLUTION)

.PHONY: fmt
fmt: ## Format code with dotnet format (whitespace, style, analyzers)
	dotnet format $(SOLUTION)

.PHONY: lint
lint: ## Fail if code is not formatted or breaks .editorconfig rules
	dotnet format $(SOLUTION) --verify-no-changes

.PHONY: build
build: ## Build the solution; warnings are errors
	dotnet build $(SOLUTION) -c $(CONFIG)

.PHONY: test
test: ## Run every test project
	dotnet test --solution $(SOLUTION) -c $(CONFIG)

.PHONY: cover
cover: ## Run tests and write Cobertura coverage to ./coverage
	dotnet test --solution $(SOLUTION) -c $(CONFIG) --coverage --coverage-output-format cobertura --results-directory coverage

.PHONY: check
check: lint build test ## Everything CI runs

.PHONY: bridge-check
bridge-check: ## Vet and test the Go notion-bridge tool
	cd $(BRIDGE) && go vet ./... && go test -race -count=1 ./...

.PHONY: clean
clean: ## Remove build artifacts
	dotnet clean $(SOLUTION) >/dev/null
	rm -rf coverage artifacts
