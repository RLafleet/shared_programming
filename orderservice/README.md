# Orders Service

HTTP сервис для управления заказами, написанный на Go.

## Структура проекта

Проект следует стандартной структуре Go приложений:

```
orderservice/
├── api/
│   └── orderservice/
│       └── orderservice.swagger.json  # Swagger документация API
├── bin/                                # Директория для скомпилированных бинарников
│   └── orderservice                    # Исполняемый файл (создается при сборке)
├── cmd/
│   └── orderservice/
│       └── main.go                     # Точка входа приложения
├── pkg/
│   └── orderservice/
│       └── transport/
│           ├── transport.go            # HTTP handlers и роутинг
│           └── transport_test.go      # Тесты для transport пакета
├── .gitignore                          # Игнорируемые файлы для git
├── .golangci.yml                       # Конфигурация golangci-lint
├── Makefile                            # Make команды для сборки и тестирования
├── go.mod                              # Go модуль и зависимости
├── go.sum                              # Checksums зависимостей
└── README.md                           # Этот файл
```

## Требования

- Go 1.18 или выше
- Make (для использования Makefile команд)
- golangci-lint (устанавливается автоматически при первом запуске `make check`)

## Установка

```bash
# Клонирование репозитория (если нужно)
git clone <repository-url>
cd orderservice

# Установка зависимостей
go mod download
```

## Команды Make

Проект использует Makefile для автоматизации задач разработки:

### `make all`
Выполняет полный цикл: обновление зависимостей, сборку, тестирование и проверку линтером.

```bash
make all
```

### `make modules`
Обновляет зависимости Go модуля, удаляет неиспользуемые.

```bash
make modules
```

### `make build`
Собирает приложение в исполняемый файл `bin/orderservice`.

```bash
make build
```

Создает директорию `bin/` если её нет, и компилирует приложение из `cmd/orderservice/main.go`.

### `make test`
Запускает все тесты в проекте.

```bash
make test
```

### `make check`
Запускает golangci-lint для проверки кода. Если линтер не установлен, автоматически установит его.

```bash
make check
```

### `make clean`
Удаляет директорию `bin/` со всеми скомпилированными файлами.

```bash
make clean
```

## Запуск приложения

### Сборка и запуск

```bash
# Сборка
make build

# Запуск
./bin/orderservice
```

### Прямой запуск без сборки

```bash
go run ./cmd/orderservice
```

### Запуск через go install

```bash
go install ./cmd/orderservice
$GOPATH/bin/orderservice
```

## API Endpoints

Сервис запускается на порту `:8000` по умолчанию.

### Базовый URL
```
http://localhost:8000
```

### Endpoints

#### `GET /`
Корневой endpoint, возвращает информацию о сервисе.

**Response:**
```json
{
  "message": "Orders API Service",
  "version": "1.0",
  "endpoints": "Available endpoints: /api/v1/orders, /api/v1/order/{id}, /api/v1/hello-world, /api/v1/kitty"
}
```

#### `GET /api/v1/orders`
Получить список всех заказов (упрощенная версия без полей Cost и OrderedAtTimestamp).

**Response:**
```json
[
  {
    "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
    "menuItems": [
      {
        "id": "f290d1ce-6c23-4b31-90e6-d701748f0851",
        "quantity": 1
      }
    ]
  }
]
```

#### `GET /api/v1/order/{id}`
Получить заказ по ID со всеми полями.

**Parameters:**
- `id` (path) - ID заказа

**Response 200:**
```json
{
  "id": "d290f1ee-6c54-4b01-90e6-d701748f0851",
  "menuItems": [
    {
      "id": "f290d1ce-6c23-4b31-90e6-d701748f0851",
      "quantity": 1
    }
  ],
  "orderedAtTimestamp": 1613758423,
  "cost": 999
}
```

**Response 404:**
```
Order not found
```

#### `GET /api/v1/hello-world`
Простой endpoint для проверки работоспособности.

**Response:**
```
Hello World!
```

#### `GET /api/v1/kitty`
Получить информацию о коте.

**Query Parameters:**
- `name` (optional) - имя кота (по умолчанию: "Koт")
- `some` (optional) - дополнительный параметр

**Response:**
```json
{
  "name": "Koт"
}
```

Или с параметрами:
```json
{
  "name": "Мурзик",
  "some": "value"
}
```

## Тестирование

### Запуск всех тестов

```bash
make test
# или
go test ./...
```

### Запуск тестов с покрытием

```bash
go test -cover ./...
```

### Запуск тестов конкретного пакета

```bash
go test ./pkg/orderservice/transport
```

### Запуск тестов с verbose выводом

```bash
go test -v ./...
```

## Линтинг и проверка кода

### Запуск линтера

```bash
make check
```

Используется [golangci-lint](https://golangci-lint.run/) с конфигурацией из `.golangci.yml`.

### Включенные линтеры

- `errcheck` - проверка обработки ошибок
- `gosimple` - упрощение кода
- `govet` - статический анализ
- `ineffassign` - неэффективные присваивания
- `staticcheck` - статический анализ
- `typecheck` - проверка типов
- `unused` - неиспользуемый код
- `gocritic` - критика кода
- `goconst` - использование констант
- `gofmt` - форматирование кода
- `goimports` - импорты
- `misspell` - проверка орфографии
- `revive` - замена golint
- `unconvert` - лишние преобразования типов
- `unparam` - неиспользуемые параметры

## Логирование

Сервис использует [logrus](https://github.com/sirupsen/logrus) для логирования.

### Формат логов
Логи записываются в формате JSON в файл `my.log`.

### Уровни логирования
- `Info` - информационные сообщения
- `Error` - ошибки
- `Fatal` - критические ошибки (завершают приложение)

### Пример лога
```json
{
  "level": "info",
  "msg": "Starting server on :8000",
  "time": "2025-11-05T00:26:00+03:00"
}
```

## Зависимости

### Основные зависимости

- **github.com/gorilla/mux** v1.8.1 - HTTP роутер и multiplexer
- **github.com/sirupsen/logrus** v1.9.3 - структурированный логгер

### Косвенные зависимости

- **golang.org/x/sys** - системные вызовы и типы

## Остановка сервиса

Сервис поддерживает graceful shutdown. Для остановки:

1. Нажмите `Ctrl+C` (SIGINT)
2. Или отправьте `SIGTERM` сигнал процессу

Сервис корректно завершит все активные соединения в течение 5 секунд.

## Разработка

### Добавление нового endpoint

1. Добавьте handler функцию в `pkg/orderservice/transport/transport.go`
2. Зарегистрируйте роут в функции `Router()`
3. Добавьте тесты в `pkg/orderservice/transport/transport_test.go`
4. Обновите Swagger документацию в `api/orderservice/orderservice.swagger.json`

### Структура кода

- **cmd/** - точки входа приложений
- **pkg/** - переиспользуемые пакеты
- **api/** - API документация (Swagger)

### Форматирование кода

```bash
go fmt ./...
```

### Проверка перед коммитом

```bash
make all
```

Это выполнит:
1. Обновление зависимостей
2. Сборку
3. Тестирование
4. Линтинг

## Примеры использования

### Получить список заказов

```bash
curl http://localhost:8000/api/v1/orders
```

### Получить заказ по ID

```bash
curl http://localhost:8000/api/v1/order/d290f1ee-6c54-4b01-90e6-d701748f0851
```

### Получить информацию о коте

```bash
curl "http://localhost:8000/api/v1/kitty?name=Мурзик&some=value"
```

## Лицензия

[Укажите лицензию если нужно]

## Автор

[Укажите автора если нужно]

