package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Определение ошибок, которые могут возникнуть при работе с продуктами
var (
	ErrProductNotFound = errors.New("product not found")  // Продукт не найден
	ErrInvalidPrice    = errors.New("invalid price")     // Недопустимая цена
	ErrInvalidQuantity = errors.New("invalid quantity")  // Недопустимое количество
)

// Product - основная сущность продукта
type Product struct {
	ID          uuid.UUID // Уникальный идентификатор продукта
	Name        string    // Название продукта
	Description string    // Описание продукта
	Price       float64   // Цена продукта
	Quantity    int       // Количество на складе
	CreatedAt   time.Time // Время создания продукта
	UpdatedAt   time.Time // Время последнего обновления продукта
}

// ProductRepository - интерфейс для работы с репозиторием продуктов
// Этот интерфейс определяет контракт для всех реализаций репозитория продуктов
type ProductRepository interface {
	// NextID - генерирует следующий уникальный идентификатор
	NextID() (uuid.UUID, error)
	
	// Store - сохраняет продукт в хранилище
	Store(product *Product) error
	
	// Find - находит продукт по идентификатору
	Find(id uuid.UUID) (*Product, error)
	
	// Delete - удаляет продукт по идентификатору
	Delete(id uuid.UUID) error
	
	// List - получает список продуктов с пагинацией
	List(page, limit int) ([]*Product, int, error)
	
	// FindByName - находит продукты по названию
	FindByName(name string) ([]*Product, error)
}