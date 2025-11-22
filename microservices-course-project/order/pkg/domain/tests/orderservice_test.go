package tests

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"order/pkg/domain/model"
	"order/pkg/domain/service"
)

// testFixture - структура для тестового окружения
type testFixture struct {
	orderService    service.Order
	repo            *mockOrderRepository
	eventDispatcher *mockEventDispatcher
}

// setup - функция для настройки тестового окружения
func setup() testFixture {
	repo := &mockOrderRepository{store: make(map[uuid.UUID]*model.Order)}
	eventDispatcher := &mockEventDispatcher{}
	orderService := service.NewOrderService(repo, eventDispatcher)

	return testFixture{
		orderService:    orderService,
		repo:            repo,
		eventDispatcher: eventDispatcher,
	}
}

// TestOrderService_CreateOrder - тест создания заказа
func TestOrderService_CreateOrder(t *testing.T) {
	// Подготавливаем тестовые данные
	customerID := uuid.Must(uuid.NewV7())

	// Настраиваем тестовое окружение
	f := setup()

	// Выполняем тестируемую операцию
	orderID, err := f.orderService.CreateOrder(customerID)

	// Проверяем результаты
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, orderID)
	
	// Проверяем, что заказ был сохранен в репозитории
	order, exists := f.repo.store[orderID]
	assert.True(t, exists)
	assert.Equal(t, customerID, order.CustomerID)
	assert.Equal(t, model.Open, order.Status)
	
	// Проверяем, что было отправлено событие
	assert.Len(t, f.eventDispatcher.events, 1)
	event := f.eventDispatcher.events[0].(model.OrderCreated)
	assert.Equal(t, "OrderCreated", event.Type())
	assert.Equal(t, orderID, event.OrderID)
	assert.Equal(t, customerID, event.CustomerID)
}

// TestOrderService_DeleteOrder - тест удаления заказа
func TestOrderService_DeleteOrder(t *testing.T) {
	// Подготавливаем тестовые данные
	customerID := uuid.Must(uuid.NewV7())

	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем заказ для удаления
	orderID, _ := f.orderService.CreateOrder(customerID)
	f.eventDispatcher.events = nil // Очищаем события

	// Выполняем тестируемую операцию
	err := f.orderService.DeleteOrder(orderID)

	// Проверяем результаты
	require.NoError(t, err)
	
	// Проверяем, что заказ помечен как удаленный
	order, exists := f.repo.store[orderID]
	assert.True(t, exists)
	assert.NotNil(t, order.DeletedAt)
	
	// Проверяем, что было отправлено событие
	assert.Len(t, f.eventDispatcher.events, 1)
	event := f.eventDispatcher.events[0].(model.OrderDeleted)
	assert.Equal(t, "OrderDeleted", event.Type())
	assert.Equal(t, orderID, event.OrderID)
}

// TestOrderService_UpdateOrderStatus - тест обновления статуса заказа
func TestOrderService_UpdateOrderStatus(t *testing.T) {
	// Подготавливаем тестовые данные
	customerID := uuid.Must(uuid.NewV7())

	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем заказ
	orderID, _ := f.orderService.CreateOrder(customerID)
	f.eventDispatcher.events = nil // Очищаем события

	// Выполняем тестируемую операцию
	err := f.orderService.UpdateOrderStatus(orderID, model.Paid)

	// Проверяем результаты
	require.NoError(t, err)
	
	// Проверяем, что статус заказа обновлен
	order, exists := f.repo.store[orderID]
	assert.True(t, exists)
	assert.Equal(t, model.Paid, order.Status)
	
	// Проверяем, что было отправлено событие
	assert.Len(t, f.eventDispatcher.events, 1)
	event := f.eventDispatcher.events[0].(model.OrderStatusChanged)
	assert.Equal(t, "OrderStatusChanged", event.Type())
	assert.Equal(t, orderID, event.OrderID)
	assert.Equal(t, model.Open, event.OldStatus)
	assert.Equal(t, model.Paid, event.NewStatus)
}

// TestOrderService_AddItem - тест добавления товара в заказ
func TestOrderService_AddItem(t *testing.T) {
	// Подготавливаем тестовые данные
	customerID := uuid.Must(uuid.NewV7())
	productID := uuid.Must(uuid.NewV7())

	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем заказ
	orderID, _ := f.orderService.CreateOrder(customerID)
	f.eventDispatcher.events = nil // Очищаем события

	// Выполняем тестируемую операцию
	itemID, err := f.orderService.AddItem(orderID, productID, 99.99, 2)

	// Проверяем результаты
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, itemID)
	
	// Проверяем, что товар был добавлен в заказ
	order, exists := f.repo.store[orderID]
	assert.True(t, exists)
	assert.Len(t, order.Items, 1)
	assert.Equal(t, itemID, order.Items[0].ID)
	assert.Equal(t, productID, order.Items[0].ProductID)
	assert.Equal(t, 99.99, order.Items[0].Price)
	assert.Equal(t, 2, order.Items[0].Quantity)
	
	// Проверяем, что было отправлено событие
	assert.Len(t, f.eventDispatcher.events, 1)
	event := f.eventDispatcher.events[0].(model.OrderItemChanged)
	assert.Equal(t, "OrderItemChanged", event.Type())
	assert.Equal(t, orderID, event.OrderID)
	assert.Equal(t, []uuid.UUID{itemID}, event.AddedItems)
}

// TestOrderService_RemoveItem - тест удаления товара из заказа
func TestOrderService_RemoveItem(t *testing.T) {
	// Подготавливаем тестовые данные
	customerID := uuid.Must(uuid.NewV7())
	productID := uuid.Must(uuid.NewV7())

	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем заказ и добавляем в него товар
	orderID, _ := f.orderService.CreateOrder(customerID)
	itemID, _ := f.orderService.AddItem(orderID, productID, 99.99, 2)
	f.eventDispatcher.events = nil // Очищаем события

	// Выполняем тестируемую операцию
	err := f.orderService.RemoveItem(orderID, itemID)

	// Проверяем результаты
	require.NoError(t, err)
	
	// Проверяем, что товар был удален из заказа
	order, exists := f.repo.store[orderID]
	assert.True(t, exists)
	assert.Empty(t, order.Items)
	
	// Проверяем, что было отправлено событие
	assert.Len(t, f.eventDispatcher.events, 1)
	event := f.eventDispatcher.events[0].(model.OrderItemChanged)
	assert.Equal(t, "OrderItemChanged", event.Type())
	assert.Equal(t, orderID, event.OrderID)
	assert.Equal(t, []uuid.UUID{itemID}, event.RemovedItems)
}

// TestOrderService_AddItemToNonOpenOrder - тест добавления товара в неоткрытый заказ
func TestOrderService_AddItemToNonOpenOrder(t *testing.T) {
	// Подготавливаем тестовые данные
	customerID := uuid.Must(uuid.NewV7())
	productID := uuid.Must(uuid.NewV7())

	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем заказ и меняем его статус
	orderID, _ := f.orderService.CreateOrder(customerID)
	_ = f.orderService.UpdateOrderStatus(orderID, model.Paid)
	f.eventDispatcher.events = nil // Очищаем события

	// Выполняем тестируемую операцию
	_, err := f.orderService.AddItem(orderID, productID, 99.99, 2)

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, service.ErrOrderNotOpen, err)
	assert.Empty(t, f.eventDispatcher.events) // Событие не должно быть отправлено
}

// mockOrderRepository - мock реализация репозитория заказов для тестирования
type mockOrderRepository struct {
	store map[uuid.UUID]*model.Order
}

// NextID - генерирует следующий уникальный идентификатор
func (m *mockOrderRepository) NextID() (uuid.UUID, error) {
	return uuid.NewV7()
}

// Store - сохраняет заказ в хранилище
func (m *mockOrderRepository) Store(order *model.Order) error {
	m.store[order.ID] = order
	return nil
}

// Find - находит заказ по идентификатору
func (m *mockOrderRepository) Find(id uuid.UUID) (*model.Order, error) {
	if order, ok := m.store[id]; ok && order.DeletedAt == nil {
		return order, nil
	}
	return nil, model.ErrOrderNotFound
}

// Delete - удаляет заказ по идентификатору
func (m *mockOrderRepository) Delete(id uuid.UUID) error {
	if order, ok := m.store[id]; ok && order.DeletedAt == nil {
		order.DeletedAt = toPtr(time.Now())
		return nil
	}
	return model.ErrOrderNotFound
}

// FindByCustomer - находит все заказы клиента
func (m *mockOrderRepository) FindByCustomer(customerID uuid.UUID) ([]*model.Order, error) {
	var orders []*model.Order
	for _, order := range m.store {
		if order.CustomerID == customerID && order.DeletedAt == nil {
			orders = append(orders, order)
		}
	}
	return orders, nil
}

// mockEventDispatcher - mock реализация диспетчера событий для тестирования
type mockEventDispatcher struct {
	events []service.Event
}

// Dispatch - отправляет событие
func (m *mockEventDispatcher) Dispatch(event service.Event) error {
	m.events = append(m.events, event)
	return nil
}

// toPtr - вспомогательная функция для создания указателя
func toPtr[V any](v V) *V {
	return &v
}