BINARY := dev-resume-mcp-server
BUILD_DIR := ./bin
CMD := ./cmd/server

.PHONY: build test lint fmt run-stdio run-http run-sse docker-build clean help

help: ## Show this help message
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

build: ## Build the binary to ./bin/
	go build -o $(BUILD_DIR)/$(BINARY) $(CMD)

test: ## Run tests with race detector
	go test -race ./...

lint: ## Run golangci-lint
	golangci-lint run ./...

fmt: ## Format source files with gofmt
	gofmt -w .

run-stdio: build ## Build and run with stdio transport (for Claude Desktop)
	$(BUILD_DIR)/$(BINARY) --transport stdio

run-http: build ## Build and run streamable HTTP server on :8080
	$(BUILD_DIR)/$(BINARY) --transport http --port 8080

run-sse: build ## Build and run SSE server on :8080
	$(BUILD_DIR)/$(BINARY) --transport sse --port 8080

docker-build: ## Build Docker image
	docker build -t $(BINARY):latest .

clean: ## Remove build artifacts
	rm -rf $(BUILD_DIR)
