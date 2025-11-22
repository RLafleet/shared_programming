GOPATH_BIN := $(shell go env GOPATH)/bin
GOLANGCI_LINT := $(GOPATH_BIN)/golangci-lint
PROTOC := protoc
PROTOC_GEN_GO := $(GOPATH_BIN)/protoc-gen-go
PROTOC_GEN_GO_GRPC := $(GOPATH_BIN)/protoc-gen-go-grpc
BINARY_NAME := orderservice

all: proto build test check

modules:
	go mod tidy

proto: install-proto-tools
	@echo "Generating gRPC code..."
	@mkdir -p api/proto/orderservicepb
	$(PROTOC) --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/proto/order_service.proto

install-proto-tools:
	@if [ ! -f $(PROTOC_GEN_GO) ]; then \
		echo "Installing protoc-gen-go..."; \
		go install google.golang.org/protobuf/cmd/protoc-gen-go@latest; \
	fi
	@if [ ! -f $(PROTOC_GEN_GO_GRPC) ]; then \
		echo "Installing protoc-gen-go-grpc..."; \
		go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest; \
	fi

build: modules proto
	@mkdir -p bin
	go build -o bin/$(BINARY_NAME) ./cmd/orderservice

test:
	go test ./...

check:
	@if [ ! -f $(GOLANGCI_LINT) ]; then \
		echo "golangci-lint not found. Installing..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
	fi
	$(GOLANGCI_LINT) run

clean:
	rm -rf bin/
	rm -rf api/proto/orderservicepb/

