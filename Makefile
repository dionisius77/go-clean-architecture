# Backend Monorepo Root Makefile
# This Makefile orchestrates all services in the monorepo

PROTOC_GEN_OPENAPIV2=$(shell which protoc-gen-openapiv2)
GOOGLEAPIS_URL := https://raw.githubusercontent.com/googleapis/googleapis/master/google/api
GRPC_GATEWAY_URL := https://raw.githubusercontent.com/grpc-ecosystem/grpc-gateway/main/protoc-gen-openapiv2/options
VALIDATE_PROTO_URL := https://raw.githubusercontent.com/envoyproxy/protoc-gen-validate/main/validate/validate.proto
GOOGLE_PROTO_FILES := \
	annotations.proto \
	http.proto \
	field_behavior.proto \
	httpbody.proto
GOOGLEProtobuf_FILES := \
	empty.proto \
	timestamp.proto \
	duration.proto \
	descriptor.proto \
	any.proto \
	struct.proto
GRPC_PROTO_FILES := \
	annotations.proto \
	openapiv2.proto
THIRD_PARTY_DIR := third_party

CONTRACT_DIR=services/$(SERVICE)/contract
SWAGGER_DIR=services/$(SERVICE)/swagger
HANDLER_DIR=services/$(SERVICE)/handler/grst
NOISE_DIR=services/$(SERVICE)/handler/grst/github.com

# Service discovery - find all services (excluding template)
SERVICES := $(shell find services -maxdepth 1 -type d -not -path "services/_template*" -not -path "services" | sed 's/services\///' | grep -v "^\.$$")

.PHONY: init-project build-all deploy-all test-all setup-all status-all help clean-all build build-prod deploy deploy-prod test test-coverage dev-run dev-setup lint lint-service fmt vet clean-service dev-setup-all lint-all lint-all-strict fmt-all vet-all tools-install fmt-check ci-check install-hooks lint-nplus1

#TODO: add strategy to handle googleapis and grpc-open-api get error 429
# Repository-level commands
init-project: grpc-gateway protoc-validate protoc-gen-validate sync

sync:
	@go work sync

tidy-all:
	@echo "Running tidy on all modules..."
	@find . -name go.mod -execdir go mod tidy \;

# Proto generation tools
googleapis: protobuf
	@mkdir -p $(THIRD_PARTY_DIR)/google/api
	@echo "🔽 Downloading googleapis protos..."
	@for file in $(GOOGLE_PROTO_FILES); do \
		curl -sSL $(GOOGLEAPIS_URL)/$$file -o $(THIRD_PARTY_DIR)/google/api/$$file; \
		echo "✅ $$file"; \
	done

protobuf:
	@mkdir -p $(THIRD_PARTY_DIR)/google/protobuf
	@echo "🔽 Downloading protobuf protos..."
	@for file in $(GOOGLEProtobuf_FILES); do \
		curl -sSL https://raw.githubusercontent.com/protocolbuffers/protobuf/main/src/google/protobuf/$$file -o $(THIRD_PARTY_DIR)/google/protobuf/$$file; \
		echo "✅ $$file"; \
	done

grpc-gateway:
	@echo "🔽 Downloading grpc-gateway protos..."
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest
	go install github.com/envoyproxy/protoc-gen-validate@latest
	@echo "✅ Done downloading grpc-gateway protos..."

grpc-open-api:
	@mkdir -p $(THIRD_PARTY_DIR)/protoc-gen-openapiv2/options
	@echo "🔽 Downloading open-api protos..."
	@for file in $(GRPC_PROTO_FILES); do \
		curl -sSL $(GRPC_GATEWAY_URL)/$$file -o $(THIRD_PARTY_DIR)/protoc-gen-openapiv2/options/$$file; \
		echo "✅ Done downloading open-api $$file protos..."; \
	done

protoc-gen-validate:
	@echo "🔽 Downloading protoc-gen-validate protos..."
	go install github.com/envoyproxy/protoc-gen-validate@latest
	@echo "✅ Done downloading protoc-gen-validate protos..."

protoc-validate:
	@mkdir -p $(THIRD_PARTY_DIR)/validate
	@echo "🔽 Downloading protoc-validate protos..."
	@curl -sSL $(VALIDATE_PROTO_URL) -o $(THIRD_PARTY_DIR)/validate/validate.proto
	@echo "✅ Done downloading protoc-validate protos..."

# Multi-service orchestration commands
build-all:
	@echo "🏗️  Building all services..."
	@for service in $(SERVICES); do \
		echo "Building $$service service..."; \
		$(MAKE) -C services/$$service build-staging || exit 1; \
	done
	@echo "✅ All services built successfully!"

test-all:
	@echo "🧪 Running tests for all services..."
	@for service in $(SERVICES); do \
		echo "Testing $$service service..."; \
		$(MAKE) -C services/$$service test || exit 1; \
	done
	@echo "✅ All tests passed successfully!"

setup-all:
	@echo "🛠️  Setting up all services..."
	@for service in $(SERVICES); do \
		echo "Setting up $$service service..."; \
		$(MAKE) -C services/$$service dev-setup || exit 1; \
	done
	@echo "✅ All services setup complete!"

status-all:
	@echo "📊 Status of all services..."
	@echo "=== Staging Environment ==="
	@for service in $(SERVICES); do \
		echo "--- $$service service ---"; \
		$(MAKE) -C services/$$service status-staging 2>/dev/null || echo "Service not deployed or error occurred"; \
		echo ""; \
	done
	@echo "=== Production Environment ==="
	@for service in $(SERVICES); do \
		echo "--- $$service service ---"; \
		$(MAKE) -C services/$$service status-production 2>/dev/null || echo "Service not deployed or error occurred"; \
		echo ""; \
	done

clean-all:
	@echo "🧹 Cleaning all services..."
	@for service in $(SERVICES); do \
		echo "Cleaning $$service service..."; \
		$(MAKE) -C services/$$service clean 2>/dev/null || true; \
	done
	@echo "🧹 Cleaning root artifacts..."
	rm -rf $(THIRD_PARTY_DIR)
	go clean -cache
	@echo "✅ All services cleaned successfully!"

# Simplified single command approach - everything from root
# Default service if not specified
SERVICE ?= core-auth

# Service discovery with default
AVAILABLE_SERVICES := $(shell find services -maxdepth 1 -type d -not -path "services/_template*" -not -path "services" | sed 's/services\///' | grep -v "^\.$$")
ifneq ($(filter generate-service,$(MAKECMDGOALS)),)
    # Skip service existence validation when bootstrapping a new service
else
ifeq ($(filter $(SERVICE),$(AVAILABLE_SERVICES)),)
    $(error Service "$(SERVICE)" not found. Available services: $(AVAILABLE_SERVICES))
endif
endif

# Service paths and configuration
SERVICE_PATH := services/$(SERVICE)

test:
	@echo "🧪 Testing $(SERVICE) service..."
	cd $(SERVICE_PATH) && go test -v ./...

test-coverage:
	@echo "📊 Running $(SERVICE) service tests with coverage..."
	cd $(SERVICE_PATH) && go test -v -race -coverprofile=coverage.out ./... && go tool cover -html=coverage.out -o coverage.html

dev-run:
	@echo "🏃 Running $(SERVICE) service locally..."
	cd $(SERVICE_PATH) && go run main.go

dev-setup:
	@echo "🛠️  Setting up $(SERVICE) service development environment..."
	cd $(SERVICE_PATH) && go mod tidy && go mod download
	@echo "✅ $(SERVICE) service development environment setup complete!"

lint:
	@echo "🔍 Running linters for $(SERVICE) service..."
	cd $(SERVICE_PATH) && golangci-lint run

lint-service:
	@echo "🔍 Running linters for $(SERVICE) service..."
	@if [ -z "$(SERVICE)" ]; then \
		echo "❌ Please specify SERVICE name: make lint-service SERVICE=core-user"; \
		exit 1; \
	fi
	@cd services/$(SERVICE) && golangci-lint run

fmt:
	@echo "📝 Formatting $(SERVICE) service code..."
	cd $(SERVICE_PATH) && go fmt ./...

vet:
	@echo "🔎 Running go vet for $(SERVICE) service..."
	cd $(SERVICE_PATH) && go vet ./...

lint-nplus1:
	@if [ -n "$(SERVICE)" ] && [ "$(origin SERVICE)" = "command line" ]; then \
		echo "🔎 Running N+1 AST Call-Graph Linter for $(SERVICE)..."; \
		go run ./lib/tools/nplus1lint ./services/$(SERVICE)/...; \
	else \
		echo "🔎 Running N+1 AST Call-Graph Linter for all services..."; \
		go run ./lib/tools/nplus1lint ./services/...; \
	fi

clean-service:
	@echo "🧹 Cleaning $(SERVICE) service build artifacts..."
	cd $(SERVICE_PATH) && rm -f coverage.out coverage.html && go clean -cache

# Backward compatibility - still support service-specific commands
build-%:
	@echo "🏗️  Building $* service..."
	$(MAKE) build SERVICE=$*

build-prod-%:
	@echo "🏗️  Building $* service for production..."
	$(MAKE) build-prod SERVICE=$*

deploy-%:
	@echo "🚀 Deploying $* service..."
	$(MAKE) deploy SERVICE=$*

deploy-prod-%:
	@echo "🚀 Deploying $* service to production..."
	$(MAKE) deploy-prod SERVICE=$*

test-%:
	@echo "🧪 Testing $* service..."
	$(MAKE) test SERVICE=$*

dev-run-%:
	@echo "🏃 Running $* service locally..."
	$(MAKE) dev-run SERVICE=$*


# Repository management commands
generate-service:
	@echo "Generating new service: $(SERVICE)..."
	@if [ -z "$(SERVICE)" ]; then \
		echo "Please specify SERVICE name: make generate-service SERVICE=new-service"; \
		exit 1; \
	fi
	@if [ -d "services/$(SERVICE)" ]; then \
		echo "Service directory already exists: services/$(SERVICE)"; \
		exit 1; \
	fi
	@set -e; \
	SERVICE_SNAKE=$$(echo "$(SERVICE)" | tr '-' '_'); \
	SERVICE_PASCAL=$$(echo "$$SERVICE_SNAKE" | awk -F'_' '{for (i = 1; i <= NF; i++) printf toupper(substr($$i,1,1)) tolower(substr($$i,2)); }'); \
	PROTO_FILE="$${SERVICE_SNAKE}_v1.proto"; \
	echo "Copying service template..."; \
	mkdir -p services/$(SERVICE); \
	cp -R services/_template/. services/$(SERVICE)/; \
	mkdir -p services/$(SERVICE)/postgres/migrations services/$(SERVICE)/postgres/models services/$(SERVICE)/postgres/schemas; \
	echo "Renaming tokenized paths..."; \
	find services/$(SERVICE) -depth -name '*__SERVICE_SNAKE__*' | while read -r path; do \
		new_path=$$(echo "$$path" | sed "s/__SERVICE_SNAKE__/$$SERVICE_SNAKE/g"); \
		mv "$$path" "$$new_path"; \
	done; \
	find services/$(SERVICE) -depth -name '*__PROTO_FILE__*' | while read -r path; do \
		new_path=$$(echo "$$path" | sed "s/__PROTO_FILE__/$$PROTO_FILE/g"); \
		mv "$$path" "$$new_path"; \
	done; \
	echo "Replacing template placeholders..."; \
	find services/$(SERVICE) -type f | while read -r file; do \
		SERVICE="$(SERVICE)" SERVICE_SNAKE="$$SERVICE_SNAKE" SERVICE_PASCAL="$$SERVICE_PASCAL" PROTO_FILE="$$PROTO_FILE" \
			perl -pi -e 's/__SERVICE__/$$ENV{SERVICE}/g; s/__SERVICE_SNAKE__/$$ENV{SERVICE_SNAKE}/g; s/__SERVICE_PASCAL__/$$ENV{SERVICE_PASCAL}/g; s/__PROTO_FILE__/$$ENV{PROTO_FILE}/g;' "$$file"; \
	done; \
	echo "Adding to workspace..."; \
	go work use ./services/$(SERVICE); \
	go work sync
	@echo "Service $(SERVICE) generated successfully!"
	@echo "Next steps:"
	@echo "1. Review initial scaffold in services/$(SERVICE)/"
	@echo "2. Run 'make protov2 SERVICE=$(SERVICE)' to generate protobuf code"
	@echo "3. Check services/$(SERVICE)/config/config.go and update value if needed"
	@echo "4. Implement your business logic and repository queries"

# Proto generation (for specific service)
protov2:
	@echo "🔧 Generating protobuf for $(SERVICE) service..."
	@if [ -z "$(SERVICE)" ]; then \
		echo "❌ Please specify SERVICE name: make protov2 SERVICE=auth"; \
		exit 1; \
	fi
	@go run lib/tools/genproto/main.go -config=services/$(SERVICE)/service.yaml

protov2-lint:
	@echo "🔧 Generating protobuf for $(SERVICE) service..."
	@if [ -z "$(SERVICE)" ]; then \
		echo "❌ Please specify SERVICE name: make protov2 SERVICE=auth"; \
		exit 1; \
	fi
	@go run lib/tools/genproto/main.go -config=services/$(SERVICE)/service.yaml
	@if [ "$(LINT)" != "0" ]; then \
		$(MAKE) lint-service SERVICE=$(SERVICE); \
	fi

# Development commands
dev-setup-all:
	@echo "🛠️  Setting up development environment for all services..."
	go mod tidy
	go work sync
	make init-project
	@echo "✅ Development environment setup complete!"

# Linting and formatting for all services
lint-all:
	@echo "🔍 Running linters across all services..."
	@for service in $(SERVICES); do \
		echo "Linting $$service service..."; \
		if (cd services/$$service && go list ./... >/dev/null 2>&1); then \
			(cd services/$$service && golangci-lint run) || exit 1; \
		else \
			echo "⚠️  Skipping $$service (missing generated files/deps for lint context)"; \
		fi; \
	done

lint-all-strict:
	@echo "🔍 Running strict linters across all services..."
	@for service in $(SERVICES); do \
		echo "Linting $$service service..."; \
		(cd services/$$service && golangci-lint run) || exit 1; \
	done

fmt-all:
	@echo "📝 Formatting code across all services..."
	go fmt ./...

tools-install:
	@echo "🛠️ Installing formatting/lint tools..."
	go install mvdan.cc/gofumpt@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "✅ Tooling installed"

fmt-go:
	@echo "📝 Formatting Go files with gofumpt + goimports..."
	@find . -type f -name '*.go' \
		-not -path './services/_template/*' \
		-not -path './third_party/*' \
		-print0 | xargs -0 gofumpt -w
	@find . -type f -name '*.go' \
		-not -path './services/_template/*' \
		-not -path './third_party/*' \
		-print0 | xargs -0 goimports -w -local go-clean-architecture
	@echo "✅ Go format complete"

fmt-check:
	@echo "🔎 Checking Go formatting..."
	@test -z "$$(find . -type f -name '*.go' \
		-not -path './services/_template/*' \
		-not -path './third_party/*' \
		-not -path './lib/proto/*' \
		-print0 | xargs -0 gofumpt -l)" || (echo "❌ gofumpt required changes, please run make fmt-go"; exit 1)
	@test -z "$$(find . -type f -name '*.go' \
		-not -path './services/_template/*' \
		-not -path './third_party/*' \
		-not -path './lib/proto/*' \
		-print0 | xargs -0 goimports -l -local go-clean-architecture)" || (echo "❌ goimports required changes, please run make fmt-go"; exit 1)
	@echo "✅ Formatting check passed"

ci-check: fmt-check lint-all-strict
	@echo "✅ CI checks passed"

install-hooks:
	@echo "🔗 Installing repository git hooks..."
	git config core.hooksPath .githooks
	chmod +x .githooks/pre-push
	@echo "✅ Hooks installed. pre-push will run: make fmt-check + nplus1lint on changed services"

vet-all:
	@echo "🔎 Running go vet across all services..."
	go vet ./...

# Clean repository
clean:
	@echo "🧹 Cleaning repository..."
	rm -rf $(THIRD_PARTY_DIR)
	go clean -cache
	@echo "✅ Repository cleaned!"

# Help command
help:
	@echo "📚 Backend Monorepo Commands:"
	@echo ""
	@echo "🔧 Repository Setup:"
	@echo "  init-project           - Initialize repository with all dependencies"
	@echo "  dev-setup-all          - Setup development environment for all services"
	@echo "  tidy-all               - Tidy all Go modules"
	@echo "  generate-service       - Generate new service (SERVICE=name)"
	@echo "  protov2                - Generate protobuf for service (SERVICE=name)"
	@echo ""
	@echo "🏗️  Multi-Service Operations:"
	@echo "  build-all              - Build all services for staging"
	@echo "  deploy-all             - Deploy all services to staging"
	@echo "  test-all               - Run tests for all services"
	@echo "  setup-all              - Setup all services"
	@echo "  status-all             - Show status of all services"
	@echo "  clean-all              - Clean all services"
	@echo ""
	@echo "🎯 Simplified Single Commands (defaults to auth service):"
	@echo "  build                  - Build default service (auth) or SERVICE=name"
	@echo "  build-prod             - Build default service for production"
	@echo "  deploy                 - Deploy default service to staging"
	@echo "  deploy-prod            - Deploy default service to production"
	@echo "  test                   - Test default service"
	@echo "  test-coverage          - Test default service with coverage"
	@echo "  dev-run                - Run default service locally"
	@echo "  dev-setup              - Setup default service development"
	@echo "  lint                   - Lint default service"
	@echo "  fmt                    - Format default service code"
	@echo "  vet                    - Run go vet for default service"
	@echo "  clean-service          - Clean default service artifacts"
	@echo ""
	@echo "🎯 Service-Specific Commands (convenience shortcuts):"
	@echo "  build-<service>        - Build specific service (e.g., build-auth)"
	@echo "  build-prod-<service>   - Build specific service for production"
	@echo "  deploy-<service>       - Deploy specific service to staging"
	@echo "  deploy-prod-<service>  - Deploy specific service to production"
	@echo "  test-<service>         - Test specific service"
	@echo "  dev-run-<service>      - Run specific service locally"
	@echo ""
	@echo "🔍 Code Quality:"
	@echo "  lint                   - Lint default service"
	@echo "  lint-all               - Run linters across all services"
	@echo "  fmt                    - Format default service code"
	@echo "  fmt-all                - Format all code across services"
	@echo "  fmt-go                 - Format all Go code with gofumpt + goimports"
	@echo "  fmt-check              - Check if Go formatting is clean"
	@echo "  ci-check               - Run formatting check + lint all"
	@echo "  tools-install          - Install gofumpt, goimports, golangci-lint"
	@echo "  install-hooks          - Install git pre-push hook (runs fmt-check + nplus1lint)"
	@echo "  vet                    - Run go vet for default service"
	@echo "  vet-all                - Run go vet across all services"
	@echo ""
	@echo "🧹 Cleanup:"
	@echo "  clean                  - Clean repository artifacts"
	@echo "  clean-all              - Clean all services and repository"
	@echo ""
	@echo "📋 Available Services: $(SERVICES)"
	@echo ""
	@echo "🚀 Quick Examples (from root directory):"
	@echo "  make build                     # Build auth service"
	@echo "  make build SERVICE=user        # Build user service"
	@echo "  make test                      # Test auth service"
	@echo "  make dev-run                    # Run auth service locally"
	@echo "  make build-auth                # Build auth service (shortcut)"
	@echo "  make generate-service SERVICE=new-service"
	@echo "  make protov2 SERVICE=auth"
