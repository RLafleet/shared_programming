# Технический обзор

Этот документ предоставляет подробный технический обзор архитектуры микросервисов, сосредотачиваясь на четырех ключевых аспектах, которые вы запросили.

## 1. Готовые gRPC API для сервисов

### Структура API сервисов
Каждый сервис предоставляет gRPC API через определения Protocol Buffer:

#### Сервис заказов
- **Proto File**: `order/api/server/orderinternal/orderinternal.proto`
- **Service**: `OrderInternalService`
- **Methods**: `Ping(PingRequest) returns (PingResponse)`
- **Generated Code**: Auto-generated gRPC server and client code

#### Сервис продуктов
- **Proto File**: `product/api/server/productinternal/productinternal.proto`
- **Service**: `ProductInternalService`
- **Methods**: `Ping(PingRequest) returns (PingResponse)`

#### Сервис пользователей
- **Proto File**: `user/api/server/userinternal/userinternal.proto`
- **Service**: `UserInternalService`
- **Methods**: `Ping(PingRequest) returns (PingResponse)`

#### Сервис платежей
- **Proto File**: `payment/api/server/paymentinternal/paymentinternal.proto`
- **Service**: `PaymentInternalService`
- **Methods**: `Ping(PingRequest) returns (PingResponse)`

#### Сервис уведомлений
- **Proto File**: `notification/api/server/notificationinternal/notificationinternal.proto`
- **Service**: `NotificationInternalService`
- **Methods**: `Ping(PingRequest) returns (PingResponse)`

### Реализация API
Each service implements its gRPC API in the infrastructure transport layer:
```go
// Example from order service
func (i *internalAPI) Ping(_ context.Context, _ *api.PingRequest) (*api.PingResponse, error) {
    return &api.PingResponse{
        Message: "pong",
    }, nil
}
```

### Benefits of This Approach
1. **Строгая типизация**: Protocol Buffers обеспечивают безопасность типов
2. **Генерация кода**: Клиентские библиотеки генерируются автоматически
3. **Производительность**: HTTP/2 и бинарная сериализация эффективны
4. **Мультиязычная поддержка**: Сервисы могут быть написаны на разных языках
5. **Контроль версий**: Файлы Proto служат документацией API

## 2. Определенные слои приложения и инфраструктуры

### Реализация чистой архитектуры
Каждый сервис следует шаблону чистой архитектуры с четким разделением ответственности:

#### Доменный слой (`pkg/domain/`)
- **Модели**: Бизнес-сущности и структуры данных
- **Сервисы**: Интерфейсы основной бизнес-логики
- **Тесты**: Доменные тесты

#### Слой приложения (`pkg/domain/service/`)
- **Варианты использования**: Бизнес-логика приложения
- **Интерфейсы сервисов**: Контракты для реализаций инфраструктуры
- **DTO**: Объекты передачи данных для межслойной коммуникации

#### Инфраструктурный слой (`pkg/infrastructure/`)
- **Транспорт**: Реализации gRPC серверов
- **Диспетчер событий**: Публикация/подписка на события (в настоящее время пусто)
- **Репозитории**: Реализации баз данных
- **Внешние сервисы**: Адаптеры для внешних API

#### Интерфейсный слой (gRPC API)
- **Protocol Buffers**: Определения API
- **Сгенерированный код**: Автоматически сгенерированный код сервера/клиента
- **Регистрация сервисов**: Привязка реализаций к gRPC сервисам

### Зависимости слоев
```
Interface Layer (gRPC) → Application Layer → Domain Layer
Infrastructure Layer ↑_________↓
```

Эта инверсия зависимостей обеспечивает:
1. **Тестируемость**: Легко мокать зависимости для модульного тестирования
2. **Гибкость**: Можно менять реализации без изменения бизнес-логики
3. **Поддерживаемость**: Изменения в одном слое не влияют на другие

## 3. Адаптеры к другим сервисам через API

### Паттерн контейнера подключений
Каждый сервис реализует контейнер подключений для управления внешними подключениями к сервисам:

#### Структура реализации
```go
// connectionscontainer.go
type connectionsContainer struct {
    db             *sqlx.DB
    testConnection grpc.ClientConnInterface  // Connection to another service
}
```

#### Управление подключениями
1. **Централизованное создание**: Все подключения создаются в одном месте
2. **Очистка ресурсов**: Правильное закрытие подключений обрабатывается автоматически
3. **Конфигурация**: Детали подключения настраиваются через переменные окружения

#### Пример использования
```go
// Creating a connection to another service
testConnection, err := grpc.NewClient(
    config.TestGRPCAddress,  // e.g., "product:8082"
    grpc.WithTransportCredentials(insecure.NewCredentials()),
)
```

#### Внедрение зависимостей
Connections are injected through dependency containers:
```go
// dependencycontainer.go
type dependencyContainer struct {
    db *sqlx.DB
}
```

### Benefits of This Approach
1. **Управление ресурсами**: Подключения правильно управляются и закрываются
2. **Конфигурация**: Детали подключения настраиваются
3. **Тестируемость**: Легко мокать подключения для тестирования
4. **Масштабируемость**: Можно легко добавлять больше подключений к сервисам

## 4. Миграции

### Система миграций
Каждый сервис имеет свою собственную систему миграций баз данных с использованием `golang-migrate`:

#### Структура файлов миграций
```
data/mysql/migrations/
├── 000001_create_test_table.up.sql    # Forward migration
└── 000001_create_test_table.down.sql  # Rollback migration
```

#### Пример файлов миграций
**Прямая миграция** (`000001_create_test_table.up.sql`):
```sql
CREATE TABLE IF NOT EXISTS test_table
(
    `id`         INT AUTO_INCREMENT,
    `message`    VARCHAR(255) NOT NULL,
    `created_at` DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (`id`)
) ENGINE = InnoDB
  CHARACTER SET = utf8mb4
  COLLATE utf8mb4_unicode_ci;
```

**Обратная миграция** (`000001_create_test_table.down.sql`):
```sql
DROP TABLE IF EXISTS test_table;
```

#### Применение миграций
Migrations are applied during service startup:
```go
// In connectionscontainer.go
if err = applyMigrations(db.DB, pathToMigrations); err != nil {
    return fmt.Errorf("migration failed: %w", err)
}
log.Infof("Migrations applied successfully")
```

### Преимущества миграций
1. **Контроль версий**: Изменения схемы базы данных отслеживаются в системе контроля версий
2. **Воспроизводимость**: Одна и та же схема может применяться в разных средах
3. **Возможность отката**: Можно откатить изменения при необходимости
4. **Независимость сервисов**: Каждый сервис управляет своей собственной схемой
5. **Автоматизация развертывания**: Миграции выполняются автоматически во время развертывания

### Стратегия миграций
1. **База данных на сервис**: Каждый сервис имеет свою собственную базу данных
2. **Независимая эволюция**: Сервисы могут развивать свои схемы независимо
3. **Автоматическое применение**: Миграции выполняются автоматически при запуске сервиса
4. **Обработка ошибок**: Запуск сервиса завершается ошибкой, если миграции не выполнены

## Текущее состояние и следующие шаги

### Что работает
✅ Все сервисы имеют правильно определенные gRPC API
✅ Слои чистой архитектуры реализованы правильно
✅ Инфраструктура подключений для межсервисной коммуникации существует
✅ Система миграций баз данных на месте

### Отсутствующие компоненты
❌ Система событий не реализована (директории диспетчера событий пусты)
❌ Сервисы в настоящее время не запущены (необходимо пересобрать и развернуть)
❌ Продвинутые паттерны, такие как автоматические выключатели, обнаружение сервисов, не реализованы

### Следующие шаги
1. **Реализовать систему событий**: Добавить возможности публикации/подписки на события
2. **Развернуть сервисы**: Пересобрать Docker образы и запустить контейнеры
3. **Добавить бизнес-логику**: Реализовать фактическую функциональность сервисов помимо ping
4. **Добавить безопасность**: Реализовать аутентификацию и авторизацию
5. **Добавить мониторинг**: Реализовать логирование, метрики и трассировку

Эта архитектура предоставляет прочную основу, которая может быть расширена в соответствии с конкретными требованиями.