# Orders Service - Полное Руководство

## 📋 Содержание

1. [Обзор проекта](#обзор-проекта)
2. [Что было реализовано](#что-было-реализовано)
3. [Как работает система](#как-работает-система)
4. [Структура проекта](#структура-проекта)
5. [Курс: Создание проекта с нуля](#курс-создание-проекта-с-нуля)

---

## 🎯 Обзор проекта

**Orders Service** - это микросервисная система управления заказами, реализованная на Go. Система обеспечивает:
- Создание заказов с проверкой доступности товаров
- Резервирование товаров на складе
- Валидацию входных данных
- Расчет стоимости на основе актуальных цен
- Получение информации о заказах и товарах

---

## ✅ Что было реализовано

### 1. Модели данных (`pkg/orderservice/models/`)

**models.go:**
- `Product` - модель товара (id, name, price, stock_quantity)
- `OrderItem` - элемент заказа (product_id, quantity, price)
- `Order` - модель заказа (id, user_id, items, status, total_amount, created_at)
- `CreateOrderRequest` - запрос на создание заказа с методом валидации

**errors.go:**
- Централизованные ошибки для обработки бизнес-логики
- `ErrInvalidUserID`, `ErrEmptyItems`, `ErrInvalidProductID`, `ErrInvalidQuantity`
- `ErrProductNotFound`, `ErrInsufficientStock`, `ErrOrderNotFound`

### 2. Репозиторий (`pkg/orderservice/repository/`)

**repository.go:**
- Интерфейс `Repository` для абстракции работы с данными
- `InMemoryRepository` - реализация в памяти с использованием sync.RWMutex
- Методы:
  - `GetProduct(id)` - получение товара
  - `GetAllProducts()` - получение всех товаров
  - `UpdateProductStock(id, quantity)` - обновление остатков
  - `CreateOrder(order)` - создание заказа
  - `GetOrder(id)` - получение заказа
  - `GetUserOrders(userID)` - получение заказов пользователя

### 3. Сервисный слой (`pkg/orderservice/service/`)

**service.go:**
- `Service` - бизнес-логика приложения
- `CreateOrder()` - создание заказа с:
  - Валидацией входных данных
  - Проверкой доступности товаров
  - Резервированием товаров на складе
  - Расчетом общей суммы
  - Откатом при ошибках (rollback)
- `GetOrder()` - получение заказа по ID
- `GetUserOrders()` - получение заказов пользователя
- `GetProduct()` / `GetAllProducts()` - работа с товарами

**service_test.go:**
- Comprehensive unit-тесты с использованием testify/mock
- 18+ тестов, покрывающих все edge cases
- Моки для изоляции зависимостей

### 4. HTTP Transport (`pkg/orderservice/transport/`)

**transport.go:**
- HTTP handlers для всех endpoints
- Middleware для логирования
- Endpoints:
  - `POST /api/v1/orders` - создание заказа
  - `GET /api/v1/orders?user_id={id}` - заказы пользователя
  - `GET /api/v1/order/{id}` - заказ по ID
  - `GET /api/v1/products` - все товары
  - `GET /api/v1/product/{id}` - товар по ID

### 5. Точка входа (`cmd/orderservice/`)

**main.go:**
- Инициализация репозитория и сервиса
- Настройка HTTP сервера
- Graceful shutdown
- Логирование в файл

### 6. Инфраструктура

- **Makefile** - автоматизация сборки, тестирования, линтинга
- **.golangci.yml** - конфигурация линтера
- **.gitignore** - игнорируемые файлы
- **api/orderservice/orderservice.swagger.json** - Swagger документация

---

## ⚙️ Как работает система

### Создание заказа (CreateOrder)

```
1. Валидация входных данных
   ↓
2. Для каждого товара в заказе:
   - Получение актуальной информации о товаре
   - Проверка достаточного количества на складе
   - Расчет стоимости с актуальной ценой
   ↓
3. Резервирование товаров на складе
   ↓
4. Создание заказа
   ↓
5. При ошибке → откат резервирования (rollback)
```

### Получение заказа

```
GET /api/v1/order/{id}
  ↓
Service.GetOrder(id)
  ↓
Repository.GetOrder(id)
  ↓
Возврат заказа или ошибка 404
```

### Получение заказов пользователя

```
GET /api/v1/orders?user_id={id}
  ↓
Service.GetUserOrders(userID)
  ↓
Repository.GetUserOrders(userID)
  ↓
Фильтрация по user_id и возврат списка
```

---

## 📁 Структура проекта

```
orderservice/
├── api/
│   └── orderservice/
│       └── orderservice.swagger.json      # Swagger документация
│
├── bin/                                    # Исполняемые файлы (создается при сборке)
│   └── orderservice
│
├── cmd/
│   └── orderservice/
│       └── main.go                        # Точка входа приложения
│
├── pkg/
│   └── orderservice/
│       ├── models/                        # Модели данных
│       │   ├── models.go                  # Order, OrderItem, Product
│       │   └── errors.go                  # Централизованные ошибки
│       │
│       ├── repository/                    # Слой доступа к данным
│       │   └── repository.go              # Интерфейс и InMemory реализация
│       │
│       ├── service/                       # Бизнес-логика
│       │   ├── service.go                 # Основная логика
│       │   └── service_test.go            # Unit-тесты с моками
│       │
│       └── transport/                    # HTTP handlers
│           └── transport.go              # HTTP endpoints и middleware
│
├── .gitignore                             # Игнорируемые файлы
├── .golangci.yml                          # Конфигурация линтера
├── Makefile                               # Команды сборки и тестирования
├── go.mod                                 # Go модуль и зависимости
├── go.sum                                 # Checksums зависимостей
├── README.md                              # Основная документация
└── README2.md                             # Это руководство
```

---

## 🎓 Курс: Создание проекта с нуля

Это пошаговое руководство поможет вам создать аналогичный проект с нуля, изучая каждый аспект.

### Этап 1: Настройка проекта (30 минут)

#### Задание 1.1: Инициализация Go модуля

```bash
# Создайте директорию проекта
mkdir orderservice
cd orderservice

# Инициализируйте Go модуль
go mod init orderService

# Укажите версию Go в go.mod
# go.mod должен содержать: go 1.18
```

**Проверка:** Убедитесь, что создан файл `go.mod` с правильным именем модуля.

#### Задание 1.2: Создание структуры директорий

```bash
# Создайте стандартную структуру Go проекта
mkdir -p cmd/orderservice
mkdir -p pkg/orderservice/{models,repository,service,transport}
mkdir -p api/orderservice
mkdir -p bin
```

**Цель:** Понять стандартную структуру Go проектов:
- `cmd/` - точки входа приложений
- `pkg/` - переиспользуемые пакеты
- `api/` - API документация

#### Задание 1.3: Установка зависимостей

```bash
# Добавьте зависимости
go get github.com/gorilla/mux
go get github.com/sirupsen/logrus
go get github.com/google/uuid
go get github.com/stretchr/testify
```

**Изучите:** Каждая библиотека и зачем она нужна:
- `gorilla/mux` - HTTP роутер
- `sirupsen/logrus` - структурированное логирование
- `google/uuid` - генерация уникальных ID
- `stretchr/testify` - тестирование и моки

---

### Этап 2: Модели данных (1 час)

#### Задание 2.1: Создание модели Product

**Файл:** `pkg/orderservice/models/models.go`

```go
package models

type Product struct {
    ID           string  `json:"id"`
    Name         string  `json:"name"`
    Price        float64 `json:"price"`
    StockQuantity int    `json:"stock_quantity"`
}
```

**Задачи:**
1. Создайте структуру `Product`
2. Добавьте JSON теги для сериализации
3. Подумайте: какие поля должны быть обязательными?

#### Задание 2.2: Создание модели OrderItem

```go
type OrderItem struct {
    ProductID string  `json:"product_id"`
    Quantity  int     `json:"quantity"`
    Price     float64 `json:"price"` // Цена на момент создания заказа
}
```

**Вопросы для размышления:**
- Почему мы храним `Price` в OrderItem, а не только ProductID?
- Что произойдет, если цена товара изменится после создания заказа?

#### Задание 2.3: Создание модели Order

```go
import "time"

type Order struct {
    ID          string     `json:"id"`
    UserID      string     `json:"user_id"`
    Items       []OrderItem `json:"items"`
    Status      string     `json:"status"`
    TotalAmount float64    `json:"total_amount"`
    CreatedAt   time.Time  `json:"created_at"`
}
```

**Задачи:**
1. Добавьте поле `CreatedAt` с типом `time.Time`
2. Подумайте: какие статусы заказа могут быть? (created, paid, shipped, cancelled)

#### Задание 2.4: Создание CreateOrderRequest с валидацией

```go
type CreateOrderRequest struct {
    UserID string      `json:"user_id"`
    Items  []OrderItem `json:"items"`
}

func (r *CreateOrderRequest) Validate() error {
    if r.UserID == "" {
        return ErrInvalidUserID
    }
    if len(r.Items) == 0 {
        return ErrEmptyItems
    }
    for _, item := range r.Items {
        if item.ProductID == "" {
            return ErrInvalidProductID
        }
        if item.Quantity <= 0 {
            return ErrInvalidQuantity
        }
    }
    return nil
}
```

**Задачи:**
1. Реализуйте метод `Validate()`
2. Проверьте все необходимые поля
3. Верните соответствующую ошибку

#### Задание 2.5: Создание централизованных ошибок

**Файл:** `pkg/orderservice/models/errors.go`

```go
package models

import "errors"

var (
    ErrInvalidUserID    = errors.New("user_id is required")
    ErrEmptyItems       = errors.New("order must contain at least one item")
    ErrInvalidProductID = errors.New("product_id is required for all items")
    ErrInvalidQuantity  = errors.New("quantity must be greater than 0")
    ErrProductNotFound  = errors.New("product not found")
    ErrInsufficientStock = errors.New("insufficient stock quantity")
    ErrOrderNotFound     = errors.New("order not found")
)
```

**Цель:** Создать централизованную систему ошибок для удобной обработки.

---

### Этап 3: Репозиторий (1.5 часа)

#### Задание 3.1: Определение интерфейса Repository

**Файл:** `pkg/orderservice/repository/repository.go`

```go
package repository

import "orderService/pkg/orderservice/models"

type Repository interface {
    // Products
    GetProduct(id string) (*models.Product, error)
    GetAllProducts() ([]models.Product, error)
    UpdateProductStock(id string, quantity int) error
    
    // Orders
    CreateOrder(order *models.Order) error
    GetOrder(id string) (*models.Order, error)
    GetUserOrders(userID string) ([]models.Order, error)
}
```

**Вопросы:**
- Почему мы создаем интерфейс, а не сразу структуру?
- Какие преимущества дает интерфейс?

#### Задание 3.2: Реализация InMemoryRepository

```go
import (
    "sync"
    "time"
    "github.com/google/uuid"
)

type InMemoryRepository struct {
    mu       sync.RWMutex
    products map[string]*models.Product
    orders   map[string]*models.Order
}

func NewInMemoryRepository() *InMemoryRepository {
    repo := &InMemoryRepository{
        products: make(map[string]*models.Product),
        orders:   make(map[string]*models.Order),
    }
    repo.initTestData()
    return repo
}
```

**Задачи:**
1. Создайте структуру с мьютексами для потокобезопасности
2. Реализуйте `initTestData()` для добавления тестовых товаров
3. Поймите: зачем нужен `sync.RWMutex`?

#### Задание 3.3: Реализация методов репозитория

**Метод GetProduct:**
```go
func (r *InMemoryRepository) GetProduct(id string) (*models.Product, error) {
    r.mu.RLock()
    defer r.mu.RUnlock()
    
    product, exists := r.products[id]
    if !exists {
        return nil, models.ErrProductNotFound
    }
    
    // Возвращаем копию, чтобы избежать изменений извне
    productCopy := *product
    return &productCopy, nil
}
```

**Задачи:**
1. Реализуйте все методы интерфейса
2. Используйте правильные типы блокировок (RLock для чтения, Lock для записи)
3. Возвращайте копии данных, а не указатели на оригиналы

**Метод CreateOrder:**
```go
func (r *InMemoryRepository) CreateOrder(order *models.Order) error {
    r.mu.Lock()
    defer r.mu.Unlock()
    
    if order.ID == "" {
        order.ID = uuid.New().String()
    }
    if order.CreatedAt.IsZero() {
        order.CreatedAt = time.Now()
    }
    
    r.orders[order.ID] = order
    return nil
}
```

**Вопросы:**
- Почему мы генерируем ID в репозитории, а не в сервисе?
- Что такое `IsZero()` для `time.Time`?

---

### Этап 4: Сервисный слой (2 часа)

#### Задание 4.1: Создание структуры Service

**Файл:** `pkg/orderservice/service/service.go`

```go
package service

import (
    "orderService/pkg/orderservice/models"
    "orderService/pkg/orderservice/repository"
)

type Service struct {
    repo repository.Repository
}

func NewService(repo repository.Repository) *Service {
    return &Service{repo: repo}
}
```

**Вопросы:**
- Что такое Dependency Injection?
- Почему Service принимает интерфейс, а не конкретную реализацию?

#### Задание 4.2: Реализация CreateOrder - Часть 1: Валидация

```go
func (s *Service) CreateOrder(req *models.CreateOrderRequest) (*models.Order, error) {
    // Валидация входных данных
    if err := req.Validate(); err != nil {
        return nil, err
    }
    
    // TODO: Проверка товаров и расчет суммы
    // TODO: Резервирование товаров
    // TODO: Создание заказа
    
    return order, nil
}
```

**Задачи:**
1. Добавьте вызов валидации в начале метода
2. Поймите: когда валидация должна происходить?

#### Задание 4.3: Реализация CreateOrder - Часть 2: Проверка товаров

```go
var totalAmount float64
items := make([]models.OrderItem, 0, len(req.Items))

for _, itemReq := range req.Items {
    // Получаем актуальную информацию о товаре
    product, err := s.repo.GetProduct(itemReq.ProductID)
    if err != nil {
        return nil, err
    }
    
    // Проверка достаточного количества товара
    if product.StockQuantity < itemReq.Quantity {
        return nil, models.ErrInsufficientStock
    }
    
    // Используем актуальную цену товара
    item := models.OrderItem{
        ProductID: itemReq.ProductID,
        Quantity:  itemReq.Quantity,
        Price:     product.Price, // Важно: используем актуальную цену
    }
    items = append(items, item)
    
    // Расчет общей суммы
    totalAmount += product.Price * float64(itemReq.Quantity)
}
```

**Вопросы:**
- Почему мы используем `product.Price`, а не `itemReq.Price`?
- Что произойдет, если один из товаров не найден?

#### Задание 4.4: Реализация CreateOrder - Часть 3: Резервирование

```go
// Резервирование товаров на складе
for _, item := range items {
    if err := s.repo.UpdateProductStock(item.ProductID, -item.Quantity); err != nil {
        // Если резервирование не удалось, откатываем уже зарезервированные товары
        s.rollbackReservation(items[:len(items)-1])
        return nil, err
    }
}
```

**Задачи:**
1. Реализуйте резервирование товаров
2. Реализуйте метод `rollbackReservation()` для отката
3. Поймите: почему нужен откат?

**Метод rollbackReservation:**
```go
func (s *Service) rollbackReservation(items []models.OrderItem) {
    for _, item := range items {
        _ = s.repo.UpdateProductStock(item.ProductID, item.Quantity)
    }
}
```

#### Задание 4.5: Реализация CreateOrder - Часть 4: Создание заказа

```go
// Создание заказа
order := &models.Order{
    UserID:      req.UserID,
    Items:       items,
    Status:      "created",
    TotalAmount: totalAmount,
}

if err := s.repo.CreateOrder(order); err != nil {
    // Если создание заказа не удалось, откатываем резервирование
    s.rollbackReservation(items)
    return nil, err
}

return order, nil
```

**Вопросы:**
- Что такое транзакционность?
- Почему мы откатываем резервирование, если создание заказа не удалось?

#### Задание 4.6: Реализация остальных методов сервиса

```go
func (s *Service) GetOrder(orderID string) (*models.Order, error) {
    return s.repo.GetOrder(orderID)
}

func (s *Service) GetUserOrders(userID string) ([]models.Order, error) {
    return s.repo.GetUserOrders(userID)
}

func (s *Service) GetProduct(productID string) (*models.Product, error) {
    return s.repo.GetProduct(productID)
}

func (s *Service) GetAllProducts() ([]models.Product, error) {
    return s.repo.GetAllProducts()
}
```

**Задачи:**
1. Реализуйте все методы
2. Поймите: когда нужна дополнительная логика в сервисе, а когда просто делегировать репозиторию?

---

### Этап 5: HTTP Transport (2 часа)

#### Задание 5.1: Создание структуры Handler

**Файл:** `pkg/orderservice/transport/transport.go`

```go
package transport

import (
    "encoding/json"
    "net/http"
    "time"
    
    "github.com/gorilla/mux"
    log "github.com/sirupsen/logrus"
    "orderService/pkg/orderservice/models"
    "orderService/pkg/orderservice/service"
)

type Handler struct {
    service *service.Service
}

func NewHandler(svc *service.Service) *Handler {
    return &Handler{service: svc}
}
```

**Вопросы:**
- Зачем нужна структура Handler?
- Почему Handler хранит service, а не repository?

#### Задание 5.2: Создание Router

```go
func Router(svc *service.Service) *mux.Router {
    h := NewHandler(svc)
    
    r := mux.NewRouter()
    
    r.HandleFunc("/", loggingMiddleware(h.rootHandler)).Methods(http.MethodGet)
    
    s := r.PathPrefix("/api/v1").Subrouter()
    
    // Новые endpoints
    s.HandleFunc("/orders", loggingMiddleware(h.createOrder)).Methods(http.MethodPost)
    s.HandleFunc("/orders", loggingMiddleware(h.getUserOrders)).Methods(http.MethodGet)
    s.HandleFunc("/order/{id}", loggingMiddleware(h.getOrder)).Methods(http.MethodGet)
    s.HandleFunc("/products", loggingMiddleware(h.getAllProducts)).Methods(http.MethodGet)
    s.HandleFunc("/product/{id}", loggingMiddleware(h.getProduct)).Methods(http.MethodGet)
    
    return r
}
```

**Задачи:**
1. Создайте роутер с использованием gorilla/mux
2. Настройте пути и методы HTTP
3. Добавьте middleware для логирования

#### Задание 5.3: Реализация createOrder handler

```go
func (h *Handler) createOrder(w http.ResponseWriter, r *http.Request) {
    var req models.CreateOrderRequest
    
    // Декодирование JSON тела запроса
    if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
        http.Error(w, "Invalid request body", http.StatusBadRequest)
        return
    }
    
    // Создание заказа через сервис
    order, err := h.service.CreateOrder(&req)
    if err != nil {
        // Обработка различных типов ошибок
        switch err {
        case models.ErrInvalidUserID, models.ErrEmptyItems, 
             models.ErrInvalidProductID, models.ErrInvalidQuantity:
            http.Error(w, err.Error(), http.StatusBadRequest)
        case models.ErrProductNotFound:
            http.Error(w, err.Error(), http.StatusNotFound)
        case models.ErrInsufficientStock:
            http.Error(w, err.Error(), http.StatusConflict)
        default:
            log.WithError(err).Error("Failed to create order")
            http.Error(w, "Internal server error", http.StatusInternalServerError)
        }
        return
    }
    
    // Успешный ответ
    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    if err := json.NewEncoder(w).Encode(order); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}
```

**Задачи:**
1. Реализуйте обработчик создания заказа
2. Правильно обработайте все типы ошибок с соответствующими HTTP статусами
3. Верните правильный статус код (201 Created для успеха)

**Вопросы:**
- Какие HTTP статус коды используются и почему?
- Когда использовать 400, 404, 409, 500?

#### Задание 5.4: Реализация остальных handlers

**getOrder handler:**
```go
func (h *Handler) getOrder(w http.ResponseWriter, r *http.Request) {
    vars := mux.Vars(r)
    orderID := vars["id"]
    
    order, err := h.service.GetOrder(orderID)
    if err != nil {
        if err == models.ErrOrderNotFound {
            http.Error(w, err.Error(), http.StatusNotFound)
        } else {
            log.WithError(err).Error("Failed to get order")
            http.Error(w, "Internal server error", http.StatusInternalServerError)
        }
        return
    }
    
    w.Header().Set("Content-Type", "application/json")
    if err := json.NewEncoder(w).Encode(order); err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
    }
}
```

**Задачи:**
1. Реализуйте все handlers
2. Используйте правильные HTTP статусы
3. Добавьте логирование ошибок

#### Задание 5.5: Создание logging middleware

```go
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        start := time.Now()
        
        wrapped := &responseWriter{
            ResponseWriter: w, 
            statusCode: http.StatusOK,
        }
        
        next(wrapped, r)
        
        log.WithFields(log.Fields{
            "method":     r.Method,
            "url":        r.URL.Path,
            "status":     wrapped.statusCode,
            "duration":   time.Since(start).String(),
            "user_agent": r.UserAgent(),
            "ip":         r.RemoteAddr,
        }).Info("HTTP request")
    }
}

type responseWriter struct {
    http.ResponseWriter
    statusCode int
}

func (rw *responseWriter) WriteHeader(code int) {
    rw.statusCode = code
    rw.ResponseWriter.WriteHeader(code)
}
```

**Вопросы:**
- Что такое middleware?
- Как работает обертка responseWriter?
- Зачем нужен statusCode в responseWriter?

---

### Этап 6: Точка входа (1 час)

#### Задание 6.1: Создание main.go

**Файл:** `cmd/orderservice/main.go`

```go
package main

import (
    "context"
    "net/http"
    "os"
    "os/signal"
    "syscall"
    "time"
    
    log "github.com/sirupsen/logrus"
    "orderService/pkg/orderservice/repository"
    "orderService/pkg/orderservice/service"
    "orderService/pkg/orderservice/transport"
)

func main() {
    // Настройка логирования
    log.SetFormatter(&log.JSONFormatter{})
    
    file, err := os.OpenFile("my.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o666)
    if err != nil {
        log.Fatal("Failed to open log file: ", err)
    }
    log.SetOutput(file)
    defer file.Close()
    
    // Инициализация репозитория и сервиса
    repo := repository.NewInMemoryRepository()
    svc := service.NewService(repo)
    
    // Создание роутера
    router := transport.Router(svc)
    
    // Настройка сервера
    serverURL := ":8000"
    srv := &http.Server{
        Addr:    serverURL,
        Handler: router,
    }
    
    // Запуск сервера в горутине
    go func() {
        log.Info("Starting server on ", serverURL)
        if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
            log.Fatal("Server failed to start: ", err)
        }
    }()
    
    // Graceful shutdown
    // TODO: Реализуйте обработку сигналов
}
```

#### Задание 6.2: Реализация Graceful Shutdown

```go
func getKillSignalChan() chan os.Signal {
    killSignalChan := make(chan os.Signal, 1)
    signal.Notify(killSignalChan, os.Interrupt, syscall.SIGTERM)
    return killSignalChan
}

func waitForKillSignal(killSignalChan <-chan os.Signal) {
    killSignal := <-killSignalChan
    switch killSignal {
    case os.Interrupt:
        log.Info("got SIGINT...")
    case syscall.SIGTERM:
        log.Info("got SIGTERM...")
    }
}

// В main():
killSignalChan := getKillSignalChan()
waitForKillSignal(killSignalChan)

log.Info("Shutting down server...")

ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
defer cancel()

if err := srv.Shutdown(ctx); err != nil {
    log.Error("Server forced to shutdown: ", err)
}
cancel()

log.Info("Server exited properly")
```

**Вопросы:**
- Что такое graceful shutdown?
- Зачем нужен context.WithTimeout?
- Что происходит с активными соединениями при shutdown?

---

### Этап 7: Тестирование (2 часа)

#### Задание 7.1: Установка testify

```bash
go get github.com/stretchr/testify
```

#### Задание 7.2: Создание мока репозитория

**Файл:** `pkg/orderservice/service/service_test.go`

```go
package service

import (
    "orderService/pkg/orderservice/models"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

type MockRepository struct {
    mock.Mock
}

func (m *MockRepository) GetProduct(id string) (*models.Product, error) {
    args := m.Called(id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*models.Product), args.Error(1)
}

// ... остальные методы
```

**Задачи:**
1. Создайте MockRepository для всех методов интерфейса
2. Используйте testify/mock для мокирования
3. Поймите: зачем нужны моки в тестах?

#### Задание 7.3: Написание теста для CreateOrder

```go
func TestCreateOrder_Success(t *testing.T) {
    mockRepo := new(MockRepository)
    svc := NewService(mockRepo)
    
    req := &models.CreateOrderRequest{
        UserID: "user-1",
        Items: []models.OrderItem{
            {ProductID: "product-1", Quantity: 2},
        },
    }
    
    product := &models.Product{
        ID:           "product-1",
        Name:         "Laptop",
        Price:        999.99,
        StockQuantity: 10,
    }
    
    // Настройка ожиданий мока
    mockRepo.On("GetProduct", "product-1").Return(product, nil)
    mockRepo.On("UpdateProductStock", "product-1", -2).Return(nil)
    mockRepo.On("CreateOrder", mock.AnythingOfType("*models.Order")).Return(nil)
    
    order, err := svc.CreateOrder(req)
    
    // Проверки
    assert.NoError(t, err)
    assert.NotNil(t, order)
    assert.Equal(t, "user-1", order.UserID)
    assert.Equal(t, 1999.98, order.TotalAmount)
    
    // Проверка, что все ожидания выполнены
    mockRepo.AssertExpectations(t)
}
```

**Задачи:**
1. Напишите тест для успешного создания заказа
2. Используйте assert для проверок
3. Проверьте все ожидания мока

#### Задание 7.4: Написание тестов для edge cases

**Тест недостаточного количества товара:**
```go
func TestCreateOrder_InsufficientStock(t *testing.T) {
    mockRepo := new(MockRepository)
    svc := NewService(mockRepo)
    
    req := &models.CreateOrderRequest{
        UserID: "user-1",
        Items: []models.OrderItem{
            {ProductID: "product-1", Quantity: 100},
        },
    }
    
    product := &models.Product{
        ID:           "product-1",
        StockQuantity: 10, // Меньше чем запрошено
    }
    
    mockRepo.On("GetProduct", "product-1").Return(product, nil)
    
    order, err := svc.CreateOrder(req)
    
    assert.Error(t, err)
    assert.Equal(t, models.ErrInsufficientStock, err)
    assert.Nil(t, order)
    mockRepo.AssertNotCalled(t, "UpdateProductStock")
    mockRepo.AssertNotCalled(t, "CreateOrder")
}
```

**Задачи:**
1. Напишите тесты для всех edge cases:
   - Несуществующий товар
   - Пустой user_id
   - Пустой список товаров
   - Невалидное количество
   - Ошибка при обновлении остатков
2. Проверьте откат при ошибках

---

### Этап 8: Инфраструктура (1 час)

#### Задание 8.1: Создание Makefile

**Файл:** `Makefile`

```makefile
GOPATH_BIN := $(shell go env GOPATH)/bin
GOLANGCI_LINT := $(GOPATH_BIN)/golangci-lint
BINARY_NAME := orderservice

all: build test check

modules:
	go mod tidy

build: modules
	@mkdir -p bin
	go build -o bin/$(BINARY_NAME) ./cmd/orderservice

test:
	go test ./...

check:
	@if [ ! -f $(GOLANGCI_LINT) ]; then \
		echo "golangci-lint not found. Installing..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
	fi
	$(GOLANGCI_LINT) run

clean:
	rm -rf bin/
```

**Задачи:**
1. Создайте Makefile с командами
2. Понять: что делает каждая команда?
3. Запустите `make all` и проверьте, что все работает

#### Задание 8.2: Настройка линтера

**Файл:** `.golangci.yml`

Изучите конфигурацию линтера и поймите:
- Какие линтеры включены?
- Зачем нужен каждый линтер?
- Как настроить исключения?

#### Задание 8.3: Создание .gitignore

**Файл:** `.gitignore`

```gitignore
# Binaries
bin/
*.exe
*.exe~
*.dll
*.so
*.dylib

# Test binary
*.test

# Output of the go coverage tool
*.out

# Dependency directories
vendor/

# Logs
*.log

# IDE
.idea/
.vscode/
```

**Задачи:**
1. Создайте .gitignore
2. Добавьте все необходимые паттерны
3. Понять: почему мы игнорируем bin/ и *.log?

---

### Этап 9: Документация (30 минут)

#### Задание 9.1: Создание README.md

**Задачи:**
1. Опишите проект
2. Добавьте инструкции по установке
3. Опишите API endpoints
4. Добавьте примеры использования

#### Задание 9.2: Создание Swagger документации

**Файл:** `api/orderservice/orderservice.swagger.json`

**Задачи:**
1. Создайте Swagger спецификацию
2. Опишите все endpoints
3. Добавьте примеры запросов и ответов

---

## 🎯 Итоговые задания для проверки знаний

### Задание 1: Добавление нового статуса заказа

**Цель:** Добавить статус "paid" для заказа

**Задачи:**
1. Добавьте метод `UpdateOrderStatus(orderID, status)` в интерфейс Repository
2. Реализуйте метод в InMemoryRepository
3. Добавьте метод в Service
4. Создайте HTTP endpoint `PATCH /api/v1/order/{id}/status`
5. Напишите тесты

### Задание 2: Добавление пагинации

**Цель:** Добавить пагинацию для GetUserOrders

**Задачи:**
1. Добавьте параметры `page` и `limit` в запрос
2. Реализуйте логику пагинации в репозитории
3. Обновите сервис
4. Обновите HTTP handler
5. Напишите тесты

### Задание 3: Добавление валидации цены

**Цель:** Проверить, что цена товара не может быть отрицательной

**Задачи:**
1. Добавьте валидацию в модель Product
2. Добавьте тест для проверки
3. Обновите ошибки

### Задание 4: Реализация отмены заказа

**Цель:** Позволить отменять заказы и возвращать товары на склад

**Задачи:**
1. Добавьте метод CancelOrder в Service
2. Проверьте, что заказ можно отменить только если статус "created"
3. Верните товары на склад
4. Обновите статус заказа
5. Создайте HTTP endpoint
6. Напишите тесты

---

## 📚 Дополнительные ресурсы

### Книги:
- "The Go Programming Language" - Alan Donovan, Brian Kernighan
- "Go in Action" - William Kennedy

### Статьи:
- [Go Project Layout](https://github.com/golang-standards/project-layout)
- [Effective Go](https://go.dev/doc/effective_go)
- [Go Testing Best Practices](https://golang.org/doc/effective_go#testing)

### Инструменты:
- [golangci-lint](https://golangci-lint.run/)
- [testify](https://github.com/stretchr/testify)
- [gorilla/mux](https://github.com/gorilla/mux)

---

## ✅ Чеклист завершения курса

- [ ] Создана структура проекта
- [ ] Реализованы модели данных с валидацией
- [ ] Создан репозиторий с интерфейсом
- [ ] Реализован сервисный слой с бизнес-логикой
- [ ] Созданы HTTP handlers
- [ ] Написаны comprehensive тесты
- [ ] Настроена инфраструктура (Makefile, линтер)
- [ ] Создана документация
- [ ] Проект собирается и тесты проходят
- [ ] Линтер не выдает ошибок

---

**Удачи в изучении Go! 🚀**

