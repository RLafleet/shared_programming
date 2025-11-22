# Результаты тестирования микросервисов

## Обзор
В этом документе представлены результаты тестирования двух микросервисов, которые были успешно развернуты:
1. Сервис заказов (Order Service)
2. Сервис продуктов (Product Service)

## Результаты тестирования

### Сервис заказов
- **Статус**: Работает успешно
- **Порт gRPC**: 8081
- **Порт базы данных**: 3307 (MySQL)
- **Имя базы данных**: order
- **Пользователь базы данных**: order
- **Статус миграций**: Успешно применены
- **Статус сервера gRPC**: Прослушивает порт :8081

### Сервис продуктов
- **Статус**: Работает успешно
- **Порт gRPC**: 8082
- **Порт базы данных**: 3308 (MySQL)
- **Имя базы данных**: product
- **Пользователь базы данных**: product
- **Статус миграций**: Успешно применены
- **Статус сервера gRPC**: Прослушивает порт :8082

## Команды для запуска

### Запуск сервиса заказов
```bash
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order
DB_PASSWORD=secret docker-compose up -d
```

### Запуск сервиса продуктов
```bash
cd /mnt/c/Projects/shared_programming/microservices-clean-start/product
DB_PASSWORD=secret docker-compose up -d
```

### Проверка статуса сервисов
```bash
# Проверка сервиса заказов
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order
docker-compose ps

# Проверка сервиса продуктов
cd /mnt/c/Projects/shared_programming/microservices-clean-start/product
docker-compose ps
```

### Просмотр логов
```bash
# Логи сервиса заказов
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order
docker-compose logs --tail=10

# Логи сервиса продуктов
cd /mnt/c/Projects/shared_programming/microservices-clean-start/product
docker-compose logs --tail=10
```

## Команды для тестирования функциональности

### Тестирование сервиса заказов
```bash
# Просмотр доступных команд сервиса заказов
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order
DB_PASSWORD=secret docker-compose exec order /app/bin/order --help

# Запуск gRPC сервиса заказов (уже запущен через docker-compose)
# DB_PASSWORD=secret docker-compose exec order /app/bin/order service

# Применение миграций базы данных заказов
# DB_PASSWORD=secret docker-compose exec order /app/bin/order migrate
```

### Тестирование сервиса продуктов
```bash
# Просмотр доступных команд сервиса продуктов
cd /mnt/c/Projects/shared_programming/microservices-clean-start/product
DB_PASSWORD=secret docker-compose exec product /app/bin/product --help

# Запуск gRPC сервиса продуктов (уже запущен через docker-compose)
# DB_PASSWORD=secret docker-compose exec product /app/bin/product service

# Применение миграций базы данных продуктов
# DB_PASSWORD=secret docker-compose exec product /app/bin/product migrate
```

### Тестирование gRPC API
```bash
# Установите grpcurl если еще не установлен
# go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# Пинг сервиса заказов через gRPC
# grpcurl -plaintext localhost:8081 order.OrderInternalService/Ping

# Пинг сервиса продуктов через gRPC
# grpcurl -plaintext localhost:8082 product.ProductInternalService/Ping
```

## Этапы проверки

Оба сервиса были проверены и работают корректно:

1. **Docker контейнеры**: Все контейнеры запущены без ошибок
2. **Подключение к базе данных**: Обе базы данных MySQL принимают соединения
3. **Миграции базы данных**: Все скрипты миграции успешно применены
4. **Серверы gRPC**: Оба сервиса слушают свои порты
5. **Логи сервисов**: Нет критических ошибок в логах

## Информация о доступе к сервисам

### Сервис заказов
- gRPC API: `localhost:8081`
- База данных: `localhost:3307` (MySQL)

### Сервис продуктов
- gRPC API: `localhost:8082`
- База данных: `localhost:3308` (MySQL)

## Окружение
- Оба сервиса запущены в Docker контейнерах
- Пароль для подключения к базам данных: secret (устанавливается через переменную окружения DB_PASSWORD)
- Сервисы используют чистую архитектуру с отдельными слоями для API, Application, Domain и Infrastructure

## Заключение
Оба микросервиса были успешно развернуты и функционируют как ожидалось. К ним можно получить доступ через соответствующие конечные точки gRPC, и они успешно подключились к своим базам данных со всеми примененными миграциями.