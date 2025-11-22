package service

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"order/pkg/domain/model"
)

// Определение ошибок, специфичных для сервиса заказов
var (
	ErrInvalidOrderStatus = errors.New("invalid order status")  // Недопустимый статус заказа
	ErrOrderNotOpen       = errors.New("order is not open")     // Заказ не открыт для изменений
)

// Event - интерфейс для доменных событий
type Event interface {
	Type() string  // Тип события
}

// EventDispatcher - интерфейс для диспетчера событий
type EventDispatcher interface {
	Dispatch(event Event) error  // Отправка события
}

// Order - интерфейс сервиса заказов
type Order interface {
	// CreateOrder - создает новый заказ для клиента
	CreateOrder(customerID uuid.UUID) (uuid.UUID, error)
	
	// GetOrder - получает информацию о заказе
	GetOrder(orderID uuid.UUID) (*model.Order, error)
	
	// DeleteOrder - удаляет заказ
	DeleteOrder(orderID uuid.UUID) error
	
	// UpdateOrderStatus - обновляет статус заказа
	UpdateOrderStatus(orderID uuid.UUID, status model.OrderStatus) error
	
	// AddItem - добавляет товар в заказ
	AddItem(orderID, productID uuid.UUID, price float64, quantity int) (uuid.UUID, error)
	
	// RemoveItem - удаляет товар из заказа
	RemoveItem(orderID, itemID uuid.UUID) error
	
	// GetOrdersByCustomer - получает все заказы клиента
	GetOrdersByCustomer(customerID uuid.UUID) ([]*model.Order, error)
}

// orderService - реализация сервиса заказов
type orderService struct {
	repo       model.OrderRepository  // Репозиторий для работы с заказами
	dispatcher EventDispatcher        // Диспетчер событий
}

// NewOrderService - создает новый экземпляр сервиса заказов
func NewOrderService(repo model.OrderRepository, dispatcher EventDispatcher) Order {
	return &orderService{
		repo:       repo,
		dispatcher: dispatcher,
	}
}

// CreateOrder - создает новый заказ для клиента
func (o *orderService) CreateOrder(customerID uuid.UUID) (uuid.UUID, error) {
	// Генерируем новый уникальный идентификатор для заказа
	orderID, err := o.repo.NextID()
	if err != nil {
		return uuid.Nil, err
	}

	// Создаем новый заказ
	currentTime := time.Now()
	order := &model.Order{
		ID:         orderID,
		CustomerID: customerID,
		Status:     model.Open,  // Новый заказ имеет статус "открыт"
		CreatedAt:  currentTime,
		UpdatedAt:  currentTime,
	}

	// Сохраняем заказ в репозитории
	err = o.repo.Store(order)
	if err != nil {
		return uuid.Nil, err
	}

	// Отправляем событие создания заказа (если диспетчер событий доступен)
	if o.dispatcher != nil {
		event := model.OrderCreated{
			OrderID:    orderID,
			CustomerID: customerID,
		}
		_ = o.dispatcher.Dispatch(event)
	}

	return orderID, nil
}

// GetOrder - получает информацию о заказе
func (o *orderService) GetOrder(orderID uuid.UUID) (*model.Order, error) {
	// Ищем заказ в репозитории
	order, err := o.repo.Find(orderID)
	if err != nil {
		return nil, err
	}

	return order, nil
}

// DeleteOrder - удаляет заказ
func (o *orderService) DeleteOrder(orderID uuid.UUID) error {
	// Удаляем заказ через репозиторий
	err := o.repo.Delete(orderID)
	if err != nil {
		return err
	}

	// Отправляем событие удаления заказа (если диспетчер событий доступен)
	if o.dispatcher != nil {
		event := model.OrderDeleted{
			OrderID: orderID,
		}
		_ = o.dispatcher.Dispatch(event)
	}

	return nil
}

// UpdateOrderStatus - обновляет статус заказа
func (o *orderService) UpdateOrderStatus(orderID uuid.UUID, status model.OrderStatus) error {
	// Получаем заказ из репозитория
	order, err := o.repo.Find(orderID)
	if err != nil {
		return err
	}

	// Проверяем, отличается ли новый статус от текущего
	if order.Status == status {
		return nil // Нет изменений, ничего не делаем
	}

	// Сохраняем старый статус для события
	oldStatus := order.Status

	// Обновляем статус заказа
	order.Status = status
	order.UpdatedAt = time.Now()

	// Сохраняем изменения в репозитории
	err = o.repo.Store(order)
	if err != nil {
		return err
	}

	// Отправляем событие изменения статуса заказа (если диспетчер событий доступен)
	if o.dispatcher != nil {
		event := model.OrderStatusChanged{
			OrderID:   orderID,
			OldStatus: oldStatus,
			NewStatus: status,
		}
		_ = o.dispatcher.Dispatch(event)
	}

	return nil
}

// AddItem - добавляет товар в заказ
func (o *orderService) AddItem(orderID, productID uuid.UUID, price float64, quantity int) (uuid.UUID, error) {
	// Получаем заказ из репозитория
	order, err := o.repo.Find(orderID)
	if err != nil {
		return uuid.Nil, err
	}

	// Проверяем, что заказ открыт для изменений
	if order.Status != model.Open {
		return uuid.Nil, ErrOrderNotOpen
	}

	// Генерируем новый идентификатор для товара
	itemID, err := o.repo.NextID()
	if err != nil {
		return uuid.Nil, err
	}

	// Создаем новый товар и добавляем его в заказ
	item := model.Item{
		ID:        itemID,
		ProductID: productID,
		Price:     price,
		Quantity:  quantity,
	}
	order.Items = append(order.Items, item)
	order.UpdatedAt = time.Now()

	// Сохраняем изменения в репозитории
	err = o.repo.Store(order)
	if err != nil {
		return uuid.Nil, err
	}

	// Отправляем событие изменения товаров в заказе (если диспетчер событий доступен)
	if o.dispatcher != nil {
		event := model.OrderItemChanged{
			OrderID:    orderID,
			AddedItems: []uuid.UUID{itemID},
		}
		_ = o.dispatcher.Dispatch(event)
	}

	return itemID, nil
}

// RemoveItem - удаляет товар из заказа
func (o *orderService) RemoveItem(orderID, itemID uuid.UUID) error {
	// Получаем заказ из репозитория
	order, err := o.repo.Find(orderID)
	if err != nil {
		return err
	}

	// Проверяем, что заказ открыт для изменений
	if order.Status != model.Open {
		return ErrOrderNotOpen
	}

	// Ищем индекс товара в заказе
	itemIndex := -1
	for i, item := range order.Items {
		if item.ID == itemID {
			itemIndex = i
			break
		}
	}

	// Если товар не найден, возвращаем ошибку
	if itemIndex == -1 {
		return model.ErrItemNotFound
	}

	// Удаляем товар из заказа
	order.Items = append(order.Items[:itemIndex], order.Items[itemIndex+1:]...)
	order.UpdatedAt = time.Now()

	// Сохраняем изменения в репозитории
	err = o.repo.Store(order)
	if err != nil {
		return err
	}

	// Отправляем событие изменения товаров в заказе (если диспетчер событий доступен)
	if o.dispatcher != nil {
		event := model.OrderItemChanged{
			OrderID:      orderID,
			RemovedItems: []uuid.UUID{itemID},
		}
		_ = o.dispatcher.Dispatch(event)
	}

	return nil
}

// GetOrdersByCustomer - получает все заказы клиента
func (o *orderService) GetOrdersByCustomer(customerID uuid.UUID) ([]*model.Order, error) {
	// Получаем заказы клиента из репозитория
	orders, err := o.repo.FindByCustomer(customerID)
	if err != nil {
		return nil, err
	}

	return orders, nil
}