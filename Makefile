.PHONY: help run test vet fmt check cross build

GO ?= go
BIN := dist/chat-tui

help: ## Show available targets
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ { printf "%-12s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

run: ## Run the bootstrap TUI
	$(GO) run ./cmd/chat-tui

test: ## Run all Go tests
	$(GO) test ./...

vet: ## Run go vet
	$(GO) vet ./...

fmt: ## Format Go source files
	gofmt -w $$(find cmd internal -name '*.go' -type f)

check: fmt test vet ## Format and run tests and vet

build: ## Build the host binary
	$(GO) build -o $(BIN) ./cmd/chat-tui

cross: ## Cross-compile for all supported targets
	@set -e; for target in darwin/arm64 darwin/amd64 linux/arm64 linux/amd64; do \
		os=$${target%/*}; arch=$${target#*/}; \
		echo "Building $$target"; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) test -c -o $(BIN)-deps-$$os-$$arch.test ./internal/bootstrap; \
		CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch $(GO) build -o $(BIN)-$$os-$$arch ./cmd/chat-tui; \
	done
