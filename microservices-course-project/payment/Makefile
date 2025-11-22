# Makefile for payment service

# Variables
BINARY=payment-service
SOURCE_FILES := $(shell find . -name '*.go' -not -path './vendor/*')

# Default target
default: build

# Build the binary
.PHONY: build
build:
	go build -o ${BINARY} ./cmd/payment

# Run the service
.PHONY: run
run:
	go run ./cmd/payment

# Install dependencies
.PHONY: deps
deps:
	go mod tidy

# Generate gRPC code from proto files
.PHONY: proto
proto:
	protoc --go_out=. --go-grpc_out=. api/server/paymentinternal/*.proto

# Run tests
.PHONY: test
test:
	go test -v ./...

# Run tests with coverage
.PHONY: test-verbose
test-verbose:
	go test -v -cover ./...

# Run go vet
.PHONY: vet
vet:
	go vet ./...

# Format code
.PHONY: fmt
fmt:
	go fmt ./...

# Clean build files
.PHONY: clean
clean:
	rm -f ${BINARY}

# Help
.PHONY: help
help:
	@echo "Available commands:"
	@echo "  build       - Build the binary"
	@echo "  run         - Run the service"
	@echo "  deps        - Install dependencies"
	@echo "  proto       - Generate gRPC code from proto files"
	@echo "  test        - Run tests"
	@echo "  test-verbose - Run tests with coverage"
	@echo "  vet         - Run go vet"
	@echo "  fmt         - Format code"
	@echo "  clean       - Clean build files"
	@echo "  help        - Show this help message"