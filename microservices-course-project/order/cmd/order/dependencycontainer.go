package main

import (
	"database/sql"

	"github.com/pkg/errors"
	
	// Импортируем наши внутренние пакеты
	orderDomain "order/pkg/domain/service"
	orderRepo "order/pkg/infrastructure/repository"
	"order/pkg/infrastructure/transport"
)

// dependencyContainer - контейнер для управления зависимостями
type dependencyContainer struct {
	// Сервисы доменного уровня
	orderService orderDomain.Order
	
	// Транспортный слой
	orderAPI transport.OrderInternalServiceServer
}

// newDependencyContainer - создает новый контейнер зависимостей
func newDependencyContainer(
	config *config,
	connections *connectionsContainer,
) (*dependencyContainer, error) {
	// Создаем репозиторий для работы с заказами
	orderRepository := orderRepo.NewOrderRepository(connections.db)
	
	// Создаем сервис для работы с заказами
	// Пока что используем nil для eventDispatcher, позже мы его реализуем
	orderService := orderDomain.NewOrderService(orderRepository, nil)
	
	// Создаем API для работы с заказами
	orderAPI := transport.NewOrderAPI(orderService)
	
	return &dependencyContainer{
		orderService: orderService,
		orderAPI:     orderAPI,
	}, nil
}