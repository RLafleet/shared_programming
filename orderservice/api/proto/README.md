# gRPC API для Orders Service

## Описание

Проект использует gRPC для типобезопасного API наряду с HTTP REST API.

## Генерация кода

### Требования

1. **protoc** (Protocol Buffer Compiler)
   ```bash
   # Ubuntu/Debian
   sudo apt-get install protobuf-compiler
   
   # macOS
   brew install protobuf
   
   # Проверка версии
   protoc --version
   ```

2. **Go плагины для protoc**
   ```bash
   go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
   go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
   ```

### Генерация

Используйте Makefile для автоматической генерации:

```bash
make proto
```

Или вручную:

```bash
protoc --go_out=. --go_opt=paths=source_relative \
    --go-grpc_out=. --go-grpc_opt=paths=source_relative \
    api/proto/order_service.proto
```

Сгенерированные файлы будут в `api/proto/orderservicepb/`.

## Использование

### Запуск сервера

```bash
make build
./bin/orderservice
```

Сервер запустит:
- HTTP REST API на порту `:8000`
- gRPC API на порту `:8001`

### Клиентский код

Пример использования gRPC клиента:

```go
package main

import (
    "context"
    "log"
    
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    "orderService/api/proto/orderservicepb"
)

func main() {
    // Подключение к gRPC серверу
    conn, err := grpc.Dial("localhost:8001", grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        log.Fatalf("Failed to connect: %v", err)
    }
    defer conn.Close()
    
    client := orderservicepb.NewOrderServiceClient(conn)
    
    // Создание заказа
    req := &orderservicepb.CreateOrderRequest{
        UserId: "user-1",
        Items: []*orderservicepb.OrderItem{
            {ProductId: "product-1", Quantity: 2},
        },
    }
    
    resp, err := client.CreateOrder(context.Background(), req)
    if err != nil {
        log.Fatalf("Failed to create order: %v", err)
    }
    
    log.Printf("Order created: %s, Total: %.2f", resp.OrderId, resp.TotalAmount)
}
```

## Структура файлов

```
api/
└── proto/
    ├── order_service.proto          # Определение сервиса и сообщений
    └── orderservicepb/              # Сгенерированные Go файлы (не коммитить)
        ├── order_service.pb.go      # Сгенерированные типы
        └── order_service_grpc.pb.go # Сгенерированный gRPC код
```

## Методы API

### CreateOrder
Создает новый заказ.

**Request:**
```protobuf
message CreateOrderRequest {
  string user_id = 1;
  repeated OrderItem items = 2;
}
```

**Response:**
```protobuf
message CreateOrderResponse {
  string order_id = 1;
  string user_id = 2;
  repeated OrderItemResponse items = 3;
  string status = 4;
  double total_amount = 5;
  string created_at = 6;
}
```

### GetOrder
Возвращает заказ по ID.

**Request:**
```protobuf
message GetOrderRequest {
  string order_id = 1;
}
```

### GetUserOrders
Возвращает все заказы пользователя.

**Request:**
```protobuf
message GetUserOrdersRequest {
  string user_id = 1;
}
```

### GetProduct
Возвращает информацию о товаре.

### GetAllProducts
Возвращает список всех товаров.

## Обработка ошибок

gRPC использует статус коды:

- `InvalidArgument` (400) - невалидные входные данные
- `NotFound` (404) - ресурс не найден
- `FailedPrecondition` (412) - недостаточно товара на складе
- `Internal` (500) - внутренняя ошибка сервера

## Интеграция с бизнес-логикой

gRPC handler (`pkg/orderservice/grpc/handler.go`) преобразует:
- gRPC запросы → доменные модели
- Доменные модели → gRPC ответы
- Ошибки сервиса → gRPC статусы

Все методы используют существующий сервисный слой, что обеспечивает единую бизнес-логику для HTTP и gRPC API.

