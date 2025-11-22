package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Определение ошибок, которые могут возникнуть при работе с заказами
var (
	ErrOrderNotFound = errors.New("order not found")     // Заказ не найден
	ErrItemNotFound  = errors.New("item not found")      // Товар в заказе не найден
)

// OrderStatus - тип для статуса заказа
type OrderStatus int

// Константы для различных статусов заказа
const (
	Open OrderStatus = iota    // Открыт (новый заказ)
	Pending                    // В ожидании
	Paid                       // Оплачен
	Cancelled                  // Отменен
)

// String - метод для преобразования статуса в строку
func (os OrderStatus) String() string {
	switch os {
	case Open:
		return "open"
	case Pending:
		return "pending"
	case Paid:
		return "paid"
	case Cancelled:
		return "cancelled"
	default:
		return "unknown"
	}
}

// Order - основная сущность заказа
type Order struct {
	ID         uuid.UUID    // Уникальный идентификатор заказа
	CustomerID uuid.UUID    // Идентификатор клиента
	Status     OrderStatus  // Статус заказа
	Items      []Item       // Список товаров в заказе
	CreatedAt  time.Time    // Время создания заказа
	UpdatedAt  time.Time    // Время последнего обновления заказа
	DeletedAt  *time.Time   // Время удаления заказа (если удален)
}

// Item - сущность товара в заказе
type Item struct {
	ID        uuid.UUID // Уникальный идентификатор товара
	ProductID uuid.UUID // Идентификатор продукта
	Price     float64   // Цена товара
	Quantity  int       // Количество товара
}

// OrderRepository - интерфейс для работы с репозиторием заказов
// Этот интерфейс определяет контракт для всех реализаций репозитория заказов
type OrderRepository interface {
	// NextID - генерирует следующий уникальный идентификатор
	NextID() (uuid.UUID, error)
	
	// Store - сохраняет заказ в хранилище
	Store(order *Order) error
	
	// Find - находит заказ по идентификатору
	Find(id uuid.UUID) (*Order, error)
	
	// Delete - удаляет заказ по идентификатору
	Delete(id uuid.UUID) error
	
	// FindByCustomer - находит все заказы клиента
	FindByCustomer(customerID uuid.UUID) ([]*Order, error)
}