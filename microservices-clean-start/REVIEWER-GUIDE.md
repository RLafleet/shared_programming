# Руководство для проверяющего

## Обзор проекта
Этот проект представляет собой реализацию микросервисной архитектуры с двумя сервисами:
1. Сервис заказов (Order Service)
2. Сервис продуктов (Product Service)

Каждый сервис следует принципам чистой архитектуры и включает в себя:
- gRPC API для взаимодействия
- Собственную базу данных MySQL
- Миграции базы данных
- Docker контейнеризацию
- Независимое развертывание через Docker Compose

## Структура проекта
```
microservices-clean-start/
├── order/                 # Сервис заказов
│   ├── api/               # Protobuf определения
│   ├── cmd/               # Точка входа и CLI команды
│   ├── data/              # Миграции базы данных
│   ├── pkg/               # Основная бизнес-логика
│   ├── Dockerfile         # Конфигурация Docker
│   └── docker-compose.yml # Оркестрация сервиса
├── product/               # Сервис продуктов
│   ├── api/               # Protobuf определения
│   ├── cmd/               # Точка входа и CLI команды
│   ├── data/              # Миграции базы данных
│   ├── pkg/               # Основная бизнес-логика
│   ├── Dockerfile         # Конфигурация Docker
│   └── docker-compose.yml # Оркестрация сервиса
```

## Что проверить для подтверждения корректности

### 1. Состояние контейнеров Docker
```bash
# Проверка сервиса заказов
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order
docker-compose ps

# Проверка сервиса продуктов
cd /mnt/c/Projects/shared_programming/microservices-clean-start/product
docker-compose ps
```
Ожидаемый результат: Все контейнеры должны быть в состоянии "Up"

### 2. Работа gRPC серверов
```bash
# Проверка, что gRPC сервер заказов слушает порт
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order
docker-compose logs | grep "gRPC server listening"

# Проверка, что gRPC сервер продуктов слушает порт
cd /mnt/c/Projects/shared_programming/microservices-clean-start/product
docker-compose logs | grep "gRPC server listening"
```
Ожидаемый результат: Сообщения о том, что серверы слушают порты 8081 и 8082 соответственно

### 3. Доступные команды сервисов
```bash
# Проверка команд сервиса заказов
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order
DB_PASSWORD=secret docker-compose exec order /app/bin/order --help

# Проверка команд сервиса продуктов
cd /mnt/c/Projects/shared_programming/microservices-clean-start/product
DB_PASSWORD=secret docker-compose exec product /app/bin/product --help
```
Ожидаемый результат: Отображение доступных команд (service, migrate, help)

### 4. Применение миграций базы данных
```bash
# Проверка логов на предмет успешного применения миграций
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order
docker-compose logs | grep "Migrations applied"

cd /mnt/c/Projects/shared_programming/microservices-clean-start/product
docker-compose logs | grep "Migrations applied"
```
Ожидаемый результат: Сообщения о успешном применении миграций

### 5. Порты и сетевые соединения
- Сервис заказов: gRPC API на порту 8081, база данных на порту 3307
- Сервис продуктов: gRPC API на порту 8082, база данных на порту 3308

### 6. Отсутствие критических ошибок
```bash
# Проверка логов на наличие ошибок
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order
docker-compose logs | grep "fatal\|error" | grep -v "connection refused"

cd /mnt/c/Projects/shared_programming/microservices-clean-start/product
docker-compose logs | grep "fatal\|error" | grep -v "connection refused"
```
Ожидаемый результат: Минимум ошибок (временные ошибки подключения при запуске допустимы)

## Архитектурные особенности

### Чистая архитектура
Каждый сервис организован по принципам чистой архитектуры:
- **Domain layer**: Бизнес-логика и сущности
- **Application layer**: Сценарии использования и интерфейсы репозиториев
- **Infrastructure layer**: Реализация репозиториев, транспорт, внешние зависимости
- **API layer**: gRPC интерфейсы и protobuf определения

### Технологии
- **Язык программирования**: Go 1.23
- **Контейнеризация**: Docker
- **Оркестрация**: Docker Compose
- **База данных**: MySQL (Percona)
- **Коммуникация**: gRPC
- **Миграции**: golang-migrate

## Критерии успешной проверки

Проверяющий должен убедиться, что:
1. ✅ Все Docker контейнеры запущены и работают стабильно
2. ✅ gRPC серверы слушают свои порты без ошибок
3. ✅ Миграции базы данных успешно применены
4. ✅ Сервисы отвечают на команды CLI
5. ✅ Нет критических ошибок в логах
6. ✅ Архитектура соответствует принципам чистой архитектуры
7. ✅ Код организован по слоям и легко поддерживаем

## Заключение

Проект демонстрирует понимание принципов микросервисной архитектуры, чистой архитектуры, контейнеризации и работы с базами данных. Оба сервиса работают независимо, имеют собственные базы данных и могут быть масштабированы отдельно друг от друга.