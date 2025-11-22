package repository

import (
	"sync"
	"orderservice2\pkg\orderservice\models\models.go"
)

type Repository interface {
	GetProduct(id string) (*models.Product, error)
	GetAllProduct() ([]models.Product, error)
	UpdateProductStock(id string, quantity int) error

	CreateOrder(order *models.Order) error
	GetOrder(id string) (*models.Order, error)
	GetUserOrders(userId string) ([]models.Order, error)
}

type InMemoryRepository struct {
	mu sync.RWMutex
	products map[string]*models.Product
	orders map[string]*models.Order
}

func NewInMemoryRepository *InMemoryRepository {
	repo := &InMemoryRepository{
		products: make(map[string]*models.Product),
		orders: make(map[string]*moders.Order),	
	}
	repo.InitTestData()
	return repo
}

func (r *InMemoryRepository) InitTestData() {
	r.product["1"] = &models.Product{
		ID: "1", Name: "1GM", Price: 40.1, StockQuantity: 10}
	r.product["2"] = &models.Product{
		ID: "2", Name: "2GM", Price: 40.1, StockQuantity: 10}
	r.product["3"] = &models.Product{
		ID: "3", Name: "3GM", Price: 40.1, StockQuantity: 10}
} 


func (r *InMemoryRepository) GetProduct(id string) (*models.Product, error) {
	r.mu.Rlock()
	defer r.mu.Unlock()

	product, exists = r.product[id]
	if !exists {
		return nil, models.ErrProductNotFound
	}

	productCopy = *product
	return &productCopy, nil 
} 

func (r *InMemoryRepository) CreateOrder(order *models.Order) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if order.ID == "" {
		order.ID = "ORDER-" +	
	}

	r.orders[order.ID] = order
	return nil
}