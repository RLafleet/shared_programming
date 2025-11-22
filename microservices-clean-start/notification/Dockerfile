FROM golang:1.23-bookworm AS builder

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Install protobuf compiler and grpc plugins
RUN apt-get update && apt-get install -y protobuf-compiler && \
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

# Copy source code
COPY . .

# Generate protobuf files
RUN protoc --go_out=. --go-grpc_out=. api/server/notificationinternal/notificationinternal.proto

# Build the binary
RUN CGO_ENABLED=0 GOOS=linux go build -mod=mod -a -installsuffix cgo -o bin/notification ./cmd/notification

# Create a minimal image
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

# Create user
RUN addgroup -g 1001 microuser && \
    adduser -u 1001 -G microuser -D -s /sbin/nologin -h /app microuser

# Set working directory
WORKDIR /app

# Copy the binary from builder stage
COPY --from=builder /app/bin/notification ./bin/notification
COPY --from=builder /app/data ./data

# Change ownership
RUN chown -R microuser:microuser /app

USER microuser

# Run the application command by default when the container starts.
ENTRYPOINT [ "/app/bin/notification" ]
# Pass `service` as argument to ENTRYPOINT if no argument passed on container run
CMD ["service"]
