package service

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"product/pkg/domain/model"
)

// Определение ошибок, специфичных для сервиса продуктов
var (
	ErrProductAlreadyExists = errors.New("product already exists") // Продукт уже существует
	ErrInvalidName          = errors.New("invalid product name")  // Недопустимое название продукта
)

// Product - интерфейс сервиса продуктов
type Product interface {
	// CreateProduct - создает новый продукт
	CreateProduct(name, description string, price float64, quantity int) (*model.Product, error)
	
	// GetProduct - получает информацию о продукте
	GetProduct(productID uuid.UUID) (*model.Product, error)
	
	// UpdateProduct - обновляет информацию о продукте
	UpdateProduct(productID uuid.UUID, name, description *string, price, quantity *int) error
	
	// DeleteProduct - удаляет продукт
	DeleteProduct(productID uuid.UUID) error
	
	// ListProducts - получает список продуктов с пагинацией
	ListProducts(page, limit int) ([]*model.Product, int, error)
	
	// SearchProducts - ищет продукты по названию
	SearchProducts(name string) ([]*model.Product, error)
}

// productService - реализация сервиса продуктов
type productService struct {
	repo model.ProductRepository
}

// NewProductService - создает новый экземпляр сервиса продуктов
func NewProductService(repo model.ProductRepository) Product {
	return &productService{
		repo: repo,
	}
}

// CreateProduct - создает новый продукт
func (p *productService) CreateProduct(name, description string, price float64, quantity int) (*model.Product, error) {
	// Валидация входных данных
	if name == "" {
		return nil, ErrInvalidName
	}
	
	if price < 0 {
		return nil, model.ErrInvalidPrice
	}
	
	if quantity < 0 {
		return nil, model.ErrInvalidQuantity
	}

	// Генерируем новый уникальный идентификатор для продукта
	productID, err := p.repo.NextID()
	if err != nil {
		return nil, err
	}

	// Создаем новый продукт
	currentTime := time.Now()
	product := &model.Product{
		ID:          productID,
		Name:        name,
		Description: description,
		Price:       price,
		Quantity:    quantity,
		CreatedAt:   currentTime,
		UpdatedAt:   currentTime,
	}

	// Сохраняем продукт в репозитории
	err = p.repo.Store(product)
	if err != nil {
		return nil, err
	}

	return product, nil
}

// GetProduct - получает информацию о продукте
func (p *productService) GetProduct(productID uuid.UUID) (*model.Product, error) {
	// Ищем продукт в репозитории
	product, err := p.repo.Find(productID)
	if err != nil {
		return nil, err
	}

	return product, nil
}

// UpdateProduct - обновляет информацию о продукте
func (p *productService) UpdateProduct(productID uuid.UUID, name, description *string, price, quantity *int) error {
	// Получаем продукт из репозитория
	product, err := p.repo.Find(productID)
	if err != nil {
		return err
	}

	// Обновляем поля, если они переданы
	if name != nil {
		if *name == "" {
			return ErrInvalidName
		}
		product.Name = *name
	}
	
	if description != nil {
		product.Description = *description
	}
	
	if price != nil {
		if *price < 0 {
			return model.ErrInvalidPrice
		}
		product.Price = float64(*price)
	}
	
	if quantity != nil {
		if *quantity < 0 {
			return model.ErrInvalidQuantity
		}
		product.Quantity = *quantity
	}

	// Обновляем время изменения
	product.UpdatedAt = time.Now()

	// Сохраняем изменения в репозитории
	err = p.repo.Store(product)
	if err != nil {
		return err
	}

	return nil
}

// DeleteProduct - удаляет продукт
func (p *productService) DeleteProduct(productID uuid.UUID) error {
	// Удаляем продукт через репозиторий
	err := p.repo.Delete(productID)
	if err != nil {
		return err
	}

	return nil
}

// ListProducts - получает список продуктов с пагинацией
func (p *productService) ListProducts(page, limit int) ([]*model.Product, int, error) {
	// Проверяем параметры пагинации
	if page < 1 {
		page = 1
	}
	
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Получаем список продуктов из репозитория
	products, total, err := p.repo.List(page, limit)
	if err != nil {
		return nil, 0, err
	}

	return products, total, nil
}

// SearchProducts - ищет продукты по названию
func (p *productService) SearchProducts(name string) ([]*model.Product, error) {
	// Ищем продукты в репозитории по названию
	products, err := p.repo.FindByName(name)
	if err != nil {
		return nil, err
	}

	return products, nil
}