.PHONY: all build clean test install run fmt lint vet deps

# Variables
BINARY_NAME=yaps
MAIN_PATH=./cmd/main.go
BUILD_DIR=./bin
GO?=go

# Build variables
VERSION?=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
LDFLAGS=-ldflags "-X main.Version=$(VERSION)"

all: deps build

## deps: Install dependencies
deps:
	$(GO) mod download
	$(GO) mod tidy

## build: Build the binary
build:
	mkdir -p $(BUILD_DIR)
	$(GO) build $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_NAME) $(MAIN_PATH)

## clean: Clean build artifacts
clean:
	$(GO) clean
	rm -rf $(BUILD_DIR)

## test: Run tests
test:
	$(GO) test -v -race -cover ./...

## test-short: Run short tests
test-short:
	$(GO) test -short -v ./...

## install: Install binary to $GOPATH/bin
install:
	$(GO) install $(LDFLAGS) $(MAIN_PATH)

## run: Run the application directly
run:
	$(GO) run $(MAIN_PATH)

## fmt: Format code
fmt:
	$(GO) fmt ./...

## lint: Run golangci-lint
lint:
	golangci-lint run ./...

## vet: Run go vet
vet:
	$(GO) vet ./...

## help: Show this help message
help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@sed -n 's/^##//p' $(MAKEFILE_LIST) | column -t -s ':' | sed -e 's/^/ /'
