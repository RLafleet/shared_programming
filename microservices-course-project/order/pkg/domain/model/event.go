package model

import "github.com/google/uuid"

// OrderCreated - событие создания заказа
type OrderCreated struct {
	OrderID    uuid.UUID // Идентификатор созданного заказа
	CustomerID uuid.UUID // Идентификатор клиента
}

// Type - возвращает тип события
func (e OrderCreated) Type() string {
	return "OrderCreated"
}

// OrderDeleted - событие удаления заказа
type OrderDeleted struct {
	OrderID uuid.UUID // Идентификатор удаленного заказа
}

// Type - возвращает тип события
func (e OrderDeleted) Type() string {
	return "OrderDeleted"
}

// OrderItemChanged - событие изменения товаров в заказе
type OrderItemChanged struct {
	OrderID      uuid.UUID   // Идентификатор заказа
	AddedItems   []uuid.UUID // Список добавленных товаров
	RemovedItems []uuid.UUID // Список удаленных товаров
}

// Type - возвращает тип события
func (e OrderItemChanged) Type() string {
	return "OrderItemChanged"
}

// OrderStatusChanged - событие изменения статуса заказа
type OrderStatusChanged struct {
	OrderID   uuid.UUID   // Идентификатор заказа
	OldStatus OrderStatus // Предыдущий статус заказа
	NewStatus OrderStatus // Новый статус заказа
}

// Type - возвращает тип события
func (e OrderStatusChanged) Type() string {
	return "OrderStatusChanged"
}