FROM golang:1.23-bookworm AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

RUN apt-get update && apt-get install -y protobuf-compiler && \
    go install google.golang.org/protobuf/cmd/protoc-gen-go@latest && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest

COPY . .

RUN protoc --go_out=. --go-grpc_out=. api/server/notificationinternal/notificationinternal.proto

RUN CGO_ENABLED=0 GOOS=linux go build -mod=mod -a -installsuffix cgo -o bin/notification ./cmd/notification

FROM alpine:latest

RUN apk --no-cache add ca-certificates

RUN addgroup -g 1001 microuser && \
    adduser -u 1001 -G microuser -D -s /sbin/nologin -h /app microuser

WORKDIR /app

COPY --from=builder /app/bin/notification ./bin/notification
COPY --from=builder /app/data ./data

RUN chown -R microuser:microuser /app

USER microuser

ENTRYPOINT [ "/app/bin/notification" ]
CMD ["service"]
