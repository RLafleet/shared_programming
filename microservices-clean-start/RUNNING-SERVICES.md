# Запуск сервисов

Это руководство объясняет, как снова запустить все микросервисы после того, как они могли быть остановлены.

## Предварительные требования

1. Установлены Docker и Docker Compose
2. Установлен Go 1.23+
3. Установлен компилятор Protocol Buffers (protoc)

## Сборка и запуск сервисов

### 1. Сервис заказов

```bash
# Перейдите в директорию сервиса заказов
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order

# Соберите Docker образ
docker build -t order .

# Запустите сервис с помощью Docker Compose
DB_PASSWORD=secret docker-compose up -d

# Проверьте, запущен ли сервис
docker-compose ps
```

### 2. Сервис продуктов

```bash
# Перейдите в директорию сервиса продуктов
cd /mnt/c/Projects/shared_programming/microservices-clean-start/product

# Соберите Docker образ
docker build -t product .

# Запустите сервис с помощью Docker Compose
DB_PASSWORD=secret docker-compose up -d

# Проверьте, запущен ли сервис
docker-compose ps
```

### 3. Сервис пользователей

```bash
# Перейдите в директорию сервиса пользователей
cd /mnt/c/Projects/shared_programming/microservices-clean-start/user

# Соберите Docker образ
docker build -t user .

# Запустите сервис с помощью Docker Compose
DB_PASSWORD=secret docker-compose up -d

# Проверьте, запущен ли сервис
docker-compose ps
```

### 4. Сервис платежей

```bash
# Перейдите в директорию сервиса платежей
cd /mnt/c/Projects/shared_programming/microservices-clean-start/payment

# Соберите Docker образ
docker build -t payment .

# Запустите сервис с помощью Docker Compose
DB_PASSWORD=secret docker-compose up -d

# Проверьте, запущен ли сервис
docker-compose ps
```

### 5. Сервис уведомлений

```bash
# Перейдите в директорию сервиса уведомлений
cd /mnt/c/Projects/shared_programming/microservices-clean-start/notification

# Соберите Docker образ
docker build -t notification .

# Запустите сервис с помощью Docker Compose
DB_PASSWORD=secret docker-compose up -d

# Проверьте, запущен ли сервис
docker-compose ps
```

## Проверка сервисов

### Проверьте, что все сервисы запущены

```bash
# Проверьте каждый сервис по отдельности
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order && docker-compose ps
cd /mnt/c/Projects/shared_programming/microservices-clean-start/product && docker-compose ps
cd /mnt/c/Projects/shared_programming/microservices-clean-start/user && docker-compose ps
cd /mnt/c/Projects/shared_programming/microservices-clean-start/payment && docker-compose ps
cd /mnt/c/Projects/shared_programming/microservices-clean-start/notification && docker-compose ps
```

### Проверьте логи сервисов

```bash
# Проверьте, слушают ли сервисы свои порты
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order && docker-compose logs | grep "gRPC server listening"
cd /mnt/c/Projects/shared_programming/microservices-clean-start/product && docker-compose logs | grep "gRPC server listening"
cd /mnt/c/Projects/shared_programming/microservices-clean-start/user && docker-compose logs | grep "gRPC server listening"
cd /mnt/c/Projects/shared_programming/microservices-clean-start/payment && docker-compose logs | grep "gRPC server listening"
cd /mnt/c/Projects/shared_programming/microservices-clean-start/notification && docker-compose logs | grep "gRPC server listening"
```

### Проверьте миграции баз данных

```bash
# Проверьте, успешно ли были применены миграции
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order && docker-compose logs | grep "Migrations applied"
cd /mnt/c/Projects/shared_programming/microservices-clean-start/product && docker-compose logs | grep "Migrations applied"
cd /mnt/c/Projects/shared_programming/microservices-clean-start/user && docker-compose logs | grep "Migrations applied"
cd /mnt/c/Projects/shared_programming/microservices-clean-start/payment && docker-compose logs | grep "Migrations applied"
cd /mnt/c/Projects/shared_programming/microservices-clean-start/notification && docker-compose logs | grep "Migrations applied"
```

## Тестирование функциональности сервисов

### Тестирование CLI команд

```bash
# Проверьте, что каждый сервис отвечает на команды
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order && DB_PASSWORD=secret docker-compose exec order /app/bin/order --help
cd /mnt/c/Projects/shared_programming/microservices-clean-start/product && DB_PASSWORD=secret docker-compose exec product /app/bin/product --help
cd /mnt/c/Projects/shared_programming/microservices-clean-start/user && DB_PASSWORD=secret docker-compose exec user /app/bin/user --help
cd /mnt/c/Projects/shared_programming/microservices-clean-start/payment && DB_PASSWORD=secret docker-compose exec payment /app/bin/payment --help
cd /mnt/c/Projects/shared_programming/microservices-clean-start/notification && DB_PASSWORD=secret docker-compose exec notification /app/bin/notification --help
```

## Устранение неполадок

### Распространенные проблемы

1. **Ошибки сборки Docker**: Убедитесь, что все зависимости правильно указаны в go.mod
2. **Конфликты портов**: Убедитесь, что другие сервисы не используют те же порты
3. **Проблемы с подключением к базе данных**: Проверьте учетные данные базы данных и сетевое подключение
4. **Ошибки миграций**: Проверьте, что файлы миграций корректны и совместимы с версией базы данных

### Проверка использования портов

```bash
# Проверьте, доступны ли необходимые порты
netstat -an | grep LISTEN | grep -E "8081|8082|8083|8084|8085|3307|3308|3309|3310|3311"
```

### Пересборка Protocol Buffers

Если вы вносите изменения в файлы .proto, вам нужно перегенерировать код Go:

```bash
# Для каждого сервиса перегенерируйте файлы protobuf
cd /mnt/c/Projects/shared_programming/microservices-clean-start/order
protoc --go_out=paths=source_relative:. --go-grpc_out=paths=source_relative:. api/server/orderinternal/orderinternal.proto

cd /mnt/c/Projects/shared_programming/microservices-clean-start/product
protoc --go_out=paths=source_relative:. --go-grpc_out=paths=source_relative:. api/server/productinternal/productinternal.proto

# И так далее для других сервисов...
```

## Справочник по портам сервисов

| Сервис | Порт gRPC | Порт базы данных |
|--------|-----------|------------------|
| Заказы | 8081 | 3307 |
| Продукты | 8082 | 3308 |
| Пользователи | 8083 | 3309 |
| Платежи | 8084 | 3310 |
| Уведомления | 8085 | 3311 |

## Переменные окружения

Каждый сервис требует установки переменной окружения `DB_PASSWORD`:

```bash
# Установите при запуске docker-compose
DB_PASSWORD=secret docker-compose up -d
```

## Остановка сервисов

Чтобы остановить все сервисы:

```bash
# В каждой директории сервиса
docker-compose down
```

Это остановит и удалит контейнеры, но сохранит тома (поэтому данные не потеряются).