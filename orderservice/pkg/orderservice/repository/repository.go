package repository

import (
	"orderService/pkg/orderservice/models"
	"sync"
	"time"

	"github.com/google/uuid"
)

// Repository предоставляет интерфейс для работы с данными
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

// InMemoryRepository - реализация репозитория в памяти
type InMemoryRepository struct {
	mu       sync.RWMutex
	products map[string]*models.Product
	orders   map[string]*models.Order
}

// NewInMemoryRepository создает новый репозиторий в памяти
func NewInMemoryRepository() *InMemoryRepository {
	repo := &InMemoryRepository{
		products: make(map[string]*models.Product),
		orders:   make(map[string]*models.Order),
	}

	// Инициализация тестовых данных
	repo.initTestData()
	return repo
}

func (r *InMemoryRepository) initTestData() {
	// Добавляем тестовые товары
	r.products["product-1"] = &models.Product{
		ID:            "product-1",
		Name:          "Laptop",
		Price:         999.99,
		StockQuantity: 10,
	}
	r.products["product-2"] = &models.Product{
		ID:            "product-2",
		Name:          "Mouse",
		Price:         29.99,
		StockQuantity: 50,
	}
	r.products["product-3"] = &models.Product{
		ID:            "product-3",
		Name:          "Keyboard",
		Price:         79.99,
		StockQuantity: 30,
	}
}

// GetProduct возвращает товар по ID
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

// GetAllProducts возвращает все товары
func (r *InMemoryRepository) GetAllProducts() ([]models.Product, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	products := make([]models.Product, 0, len(r.products))
	for _, product := range r.products {
		products = append(products, *product)
	}
	return products, nil
}

// UpdateProductStock обновляет количество товара на складе
func (r *InMemoryRepository) UpdateProductStock(id string, quantity int) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	product, exists := r.products[id]
	if !exists {
		return models.ErrProductNotFound
	}

	if product.StockQuantity+quantity < 0 {
		return models.ErrInsufficientStock
	}

	product.StockQuantity += quantity
	return nil
}

// CreateOrder создает новый заказ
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

// GetOrder возвращает заказ по ID
func (r *InMemoryRepository) GetOrder(id string) (*models.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	order, exists := r.orders[id]
	if !exists {
		return nil, models.ErrOrderNotFound
	}

	// Возвращаем копию
	orderCopy := *order
	orderCopy.Items = make([]models.OrderItem, len(order.Items))
	copy(orderCopy.Items, order.Items)
	return &orderCopy, nil
}

// GetUserOrders возвращает все заказы пользователя
func (r *InMemoryRepository) GetUserOrders(userID string) ([]models.Order, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	orders := make([]models.Order, 0)
	for _, order := range r.orders {
		if order.UserID == userID {
			orderCopy := *order
			orderCopy.Items = make([]models.OrderItem, len(order.Items))
			copy(orderCopy.Items, order.Items)
			orders = append(orders, orderCopy)
		}
	}
	return orders, nil
}
