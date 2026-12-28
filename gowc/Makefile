BIN := bin/gowc

.PHONY: help build run test clean

help: ## Show available commands
	@awk -F ':.*## ' '/^[a-zA-Z_-]+:.*## / { printf " %-20s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

build: ## Build the binary
	mkdir -p bin
	CGO_ENABLED=0 go build -o $(BIN) ./cmd/gowc

run: build ## Build and run the application
	./$(BIN)

test: ## Run tests with race detection and coverage
	go test -race -coverprofile=coverage.out ./...

clean: ## Remove build artifacts and coverage
	rm -rf bin coverage.out
