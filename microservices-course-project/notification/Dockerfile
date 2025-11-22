# Используем официальный образ Go как базовый
FROM golang:1.23-alpine AS builder

# Устанавливаем зависимости для генерации protobuf
RUN apk add --no-cache \
    protobuf

# Устанавливаем рабочую директорию
WORKDIR /app

# Устанавливаем переменную окружения для модулей Go
ENV GO111MODULE=on

# Копируем файлы модулей
COPY go.mod go.sum ./

# Загружаем зависимости
RUN go mod download

# Устанавливаем protoc-gen-go и protoc-gen-go-grpc с более стабильными версиями
RUN go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.28.0 && \
    go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.2.0

# Копируем исходный код
COPY . .

# Обновляем зависимости
RUN go mod tidy

# Генерируем protobuf файлы
RUN protoc --go_out=. --go-grpc_out=. pkg/infrastructure/transport/notificationinternal/notificationinternal.proto

# Копируем сгенерированные файлы в правильное место, если они были созданы в неправильном месте
RUN find . -path "./notification/pkg/infrastructure/transport/notificationinternal/*.pb.go" -exec cp {} pkg/infrastructure/transport/notificationinternal/ \; 2>/dev/null || true

# Компилируем приложение
RUN CGO_ENABLED=0 GOOS=linux go build -mod=mod -a -installsuffix cgo -o notification-service ./cmd/notification

# Используем минимальный образ Alpine для финального образа
FROM alpine:latest

# Устанавливаем рабочую директорию
WORKDIR /root/

# Копируем скомпилированное приложение из builder stage
COPY --from=builder /app/notification-service .

# Открываем порт для gRPC
EXPOSE 50055

# Команда для запуска приложения
CMD ["./notification-service", "service"]