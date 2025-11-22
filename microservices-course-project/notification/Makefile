# Makefile для микросервиса уведомлений

# Переменные
APP_NAME = notification-service
DOCKER_COMPOSE = docker-compose
GO = go

# Цель по умолчанию
.PHONY: default
default: build

# Сборка приложения
.PHONY: build
build:
	$(GO) build -o $(APP_NAME) ./cmd/notification

# Запуск приложения локально
.PHONY: run
run: build
	./$(APP_NAME) service

# Запуск тестов
.PHONY: test
test:
	$(GO) test ./...

# Запуск тестов с подробным выводом
.PHONY: test-verbose
test-verbose:
	$(GO) test -v ./...

# Запуск docker-compose
.PHONY: up
up:
	$(DOCKER_COMPOSE) up -d

# Остановка docker-compose
.PHONY: down
down:
	$(DOCKER_COMPOSE) down

# Просмотр логов docker-compose
.PHONY: logs
logs:
	$(DOCKER_COMPOSE) logs -f

# Миграция базы данных
.PHONY: migrate
migrate:
	$(DOCKER_COMPOSE) run --rm notification-migrator

# Очистка
.PHONY: clean
clean:
	rm -f $(APP_NAME)

# Установка зависимостей
.PHONY: deps
deps:
	$(GO) mod tidy

# Генерация gRPC кода из proto файлов
.PHONY: proto
proto:
	protoc --go_out=. --go-grpc_out=. api/server/notificationinternal/notificationinternal.proto

# Проверка кода с помощью vet
.PHONY: vet
vet:
	$(GO) vet ./...

# Форматирование кода
.PHONY: fmt
fmt:
	$(GO) fmt ./...