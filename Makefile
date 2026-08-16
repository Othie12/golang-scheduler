# Define variables
APP_NAME = scoul-scheduler
HTTP_NAME = http
GO_FILES = $(shell find . -name '*.go')
GO_MOD_FILES = go.mod go.sum

# Default target
.PHONY: all
all: build

# Build the main application's http listener
.PHONY: build-http
build-http:
	@echo "Building the main application's http listener..."
	@go build -o bin/$(HTTP_NAME) cmd/$(HTTP_NAME)/main.go

# Build the main application
.PHONY: build
build:
	@echo "Building the main application..."
	@go build -o bin/$(APP_NAME) cmd/$(APP_NAME)/main.go

# Run the main application
.PHONY: run
run-http: build-http
	@echo "Running the main application's http listener..."
	@bin/$(HTTP_NAME)

# Run the main application
.PHONY: run
run: build
	@echo "Running the main application..."
	@bin/$(APP_NAME)

# Run tests
.PHONY: test
test:
	@echo "\nRunning tests..."
	@go test -v ./...

# Format the code
.PHONY: fmt
fmt:
	@echo "\nFormatting the code..."
	@go fmt $(GO_FILES)

# Lint the code
.PHONY: lint
lint:
	@echo "\nLinting the code..."
	@golangci-lint run

# Clean up build artifacts
.PHONY: clean
clean:
	@echo "\nCleaning up build artifacts..."
	@rm -rf bin/

# Check for missing or unused dependencies
.PHONY: tidy
tidy:
	@echo "Tidying up Go modules..."
	@go mod tidy
	@go mod verify

# Verify that the Go modules are consistent
.PHONY: verify
verify:
	@echo "Verifying Go modules..."
	@go mod verify

# Help message
.PHONY: help
help:
	@echo "Makefile commands:"
	@echo "  all          	- Build the main application"
	@echo "  build        	- Build the main application"
	@echo "  build-http        	- Build the main application's http listener"
	@echo "  run          	- Run the main application"
	@echo "  run-http          	- Run the main application's http listener"
	@echo "  test         	- Run tests"
	@echo "  fmt          	- Format the code"
	@echo "  lint         	- Lint the code"
	@echo "  clean        	- Clean up build artifacts"
	@echo "  tidy        	- Tidy up Go modules"
	@echo "  verify       	- Verify Go modules"
	@echo "  help         	- Show this help message\n"
