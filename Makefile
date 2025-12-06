# Go parameters
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOMOD=$(GOCMD) mod
GOFMT=gofmt
GOVET=$(GOCMD) vet

# Binary names
BINARY_SERVER=chorus
BINARY_CLIENT=chorus-cli

# Build directories
BUILD_DIR=bin

# Version information
VERSION := $(shell git describe --tags --always --dirty)
LDFLAGS := -ldflags "-X main.version=$(VERSION)"

.PHONY: build build-server build-client clean test test-unit test-integration run-cluster

# Build all binaries
build: build-server build-client

# Build server binary
build-server:
	@echo "Building server binary..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_SERVER) ./cmd/chorus

# Build client binary
build-client:
	@echo "Building client binary..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 $(GOBUILD) $(LDFLAGS) -o $(BUILD_DIR)/$(BINARY_CLIENT) ./cmd/cli


# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	$(GOCLEAN)
	rm -rf $(BUILD_DIR)/

# Run unit tests
test-unit:
	@echo "Running unit tests..."
	$(GOTEST) ./internal/... -v -count=1

# Run integration tests
test-integration:
	@echo "Running integration tests..."
	$(GOTEST) ./test/... -v -count=1

# Run all tests
test: test-unit test-integration

# Run cluster
run-cluster: build
	@echo "Starting cluster..."
	./scripts/cluster.sh
