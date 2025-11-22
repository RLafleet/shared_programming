# Makefile для управления всей системой микросервисов

# Переменные
DOCKER_COMPOSE = docker-compose

# Цель по умолчанию
.PHONY: default
default: help

# Запуск всей системы
.PHONY: up
up:
	$(DOCKER_COMPOSE) up -d

# Остановка всей системы
.PHONY: down
down:
	$(DOCKER_COMPOSE) down

# Просмотр логов всей системы
.PHONY: logs
logs:
	$(DOCKER_COMPOSE) logs -f

# Миграция баз данных всех сервисов
.PHONY: migrate
migrate:
	$(DOCKER_COMPOSE) run --rm order-migrator
	$(DOCKER_COMPOSE) run --rm product-migrator
	$(DOCKER_COMPOSE) run --rm user-migrator
	$(DOCKER_COMPOSE) run --rm payment-migrator
	$(DOCKER_COMPOSE) run --rm notification-migrator

# Запуск всей системы с миграцией
.PHONY: start
start: up migrate

# Остановка и удаление всех контейнеров и volumes
.PHONY: clean
clean:
	$(DOCKER_COMPOSE) down -v

# Просмотр статуса всех сервисов
.PHONY: status
status:
	$(DOCKER_COMPOSE) ps

# Запуск тестов для всех сервисов
.PHONY: test
test:
	cd order && make test
	cd product && make test
	cd user && make test
	cd payment && make test
	cd notification && make test

# Запуск тестов с подробным выводом для всех сервисов
.PHONY: test-verbose
test-verbose:
	cd order && make test-verbose
	cd product && make test-verbose
	cd user && make test-verbose
	cd payment && make test-verbose
	cd notification && make test-verbose

# Сборка всех сервисов
.PHONY: build
build:
	cd order && make build
	cd product && make build
	cd user && make build
	cd payment && make build
	cd notification && make build

# Установка зависимостей для всех сервисов
.PHONY: deps
deps:
	cd order && make deps
	cd product && make deps
	cd user && make deps
	cd payment && make deps
	cd notification && make deps

# Генерация gRPC кода для всех сервисов
.PHONY: proto
proto:
	cd order && make proto
	cd product && make proto
	cd user && make proto
	cd payment && make proto
	cd notification && make proto

# Проверка кода с помощью vet для всех сервисов
.PHONY: vet
vet:
	cd order && make vet
	cd product && make vet
	cd user && make vet
	cd payment && make vet
	cd notification && make vet

# Форматирование кода для всех сервисов
.PHONY: fmt
fmt:
	cd order && make fmt
	cd product && make fmt
	cd user && make fmt
	cd payment && make fmt
	cd notification && make fmt

# Помощь
.PHONY: help
help:
	@echo "Доступные команды:"
	@echo "  up          - Запуск всей системы"
	@echo "  down        - Остановка всей системы"
	@echo "  start       - Запуск всей системы с миграцией баз данных"
	@echo "  logs        - Просмотр логов всей системы"
	@echo "  migrate     - Миграция баз данных всех сервисов"
	@echo "  status      - Просмотр статуса всех сервисов"
	@echo "  test        - Запуск тестов для всех сервисов"
	@echo "  test-verbose - Запуск тестов с подробным выводом для всех сервисов"
	@echo "  build       - Сборка всех сервисов"
	@echo "  clean       - Остановка и удаление всех контейнеров и volumes"
	@echo "  deps        - Установка зависимостей для всех сервисов"
	@echo "  proto       - Генерация gRPC кода для всех сервисов"
	@echo "  vet         - Проверка кода с помощью vet для всех сервисов"
	@echo "  fmt         - Форматирование кода для всех сервисов"
	@echo "  help        - Показать это сообщение"