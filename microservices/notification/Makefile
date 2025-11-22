GOPATH_BIN := $(shell go env GOPATH)/bin
PROTOC := protoc
PROTOC_GEN_GO := $(GOPATH_BIN)/protoc-gen-go
PROTOC_GEN_GO_GRPC := $(GOPATH_BIN)/protoc-gen-go-grpc
BINARY_NAME := notification

all: proto build

modules:
	go mod tidy

proto: install-proto-tools
	@echo "Generating gRPC code..."
	$(PROTOC) --go_out=. --go_opt=paths=source_relative \
		--go-grpc_out=. --go-grpc_opt=paths=source_relative \
		api/server/notificationinternal/notificationinternal.proto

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
	go build -o bin/$(BINARY_NAME) ./cmd/notification

run: build
	./bin/$(BINARY_NAME) service

migrate: build
	./bin/$(BINARY_NAME) migrate

test:
	go test ./...

up:
	DB_PASSWORD=secret docker-compose up -d

down:
	docker-compose down

logs:
	docker-compose logs -f

clean:
	rm -rf bin/

.PHONY: all modules proto install-proto-tools build run migrate test up down logs clean