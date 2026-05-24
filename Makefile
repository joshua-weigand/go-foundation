# ==============================================================================
# go-foundation Monorepo Core Engine
# ==============================================================================

SHELL := /bin/bash

# Automatically discover all directories containing a go.mod file
MODULES := $(shell find . -name "go.mod" -not -path "*/.*" | sed 's|/go.mod||g' | sort)

.PHONY: all help init tidy fmt vet test build clean

all: init tidy fmt vet test build ## Run the complete verification lifecycle across all modules

help: ## Display this help screen with target descriptions
	@echo -e "\033[1mUsage:\033[0m make \033[36m<target>\033[0m"
	@echo ""
	@echo -e "\033[1mTargets:\033[0m"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

init: ## Rebuild the local go.work file for local development workspace symmetry
	@echo "💼 Initializing Go Workspace..."
	@chmod +x setup.sh
	@./setup.sh

tidy: ## Run 'go mod tidy' on all modules to clean up dependencies
	@echo "🧹 Tidying Go modules..."
	@for mod in $(MODULES); do \
		echo "👉 Tidy: $$mod"; \
		(cd $$mod && go mod tidy) || exit 1; \
	done

fmt: ## Enforce standard formatting across all Go files
	@echo "🎨 Formatting source files..."
	@for mod in $(MODULES); do \
		(cd $$mod && go fmt ./...) || exit 1; \
	done

vet: ## Execute static analysis validation using native compiler checks
	@echo "🔍 Vetting source code..."
	@for mod in $(MODULES); do \
		echo "👉 Vet: $$mod"; \
		(cd $$mod && go vet ./...) || exit 1; \
	done

test: ## Execute isolated unit tests with race detection and cross-module deadlines
	@echo "🧪 Running unit tests with race detection..."
	@for mod in $(MODULES); do \
		echo "👉 Testing: $$mod"; \
		(cd $$mod && go test -v -race -timeout 30s ./...) || exit 1; \
	done

build: ## Validate compilation capabilities across all sub-modules without saving a binary
	@echo "🏗️  Validating module compilation..."
	@for mod in $(MODULES); do \
		echo "👉 Compiling: $$mod"; \
		(cd $$mod && go build -o /dev/null ./...) || exit 1; \
	done

clean: ## Purge local Go workspace files, intermediate test build caches, and coverage outputs
	@echo "🧼 Cleaning build test artifacts and workspace files..."
	rm -f go.work go.work.sum
	find . -name "*.test" -delete
	find . -name "*.out" -delete

# Custom target hook allowing you to run a command on a specific module path context
# Example execution syntax: make component-servers/http target=test
component-%:
	@echo "🎯 Triggering isolated action on module $*"
	@if [ -d "$*" ]; then \
		cd $* && go $(target) ./...; \
	else \
		echo "❌ Target module subdirectory '$*' could not be found."; \
	fi