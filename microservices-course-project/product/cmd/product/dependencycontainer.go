package main

import (
	// Импортируем наши внутренние пакеты
	productDomain "product/pkg/domain/service"
	productRepo "product/pkg/infrastructure/repository"
	"product/pkg/infrastructure/transport"
	api "product/pkg/infrastructure/transport/productinternal"
)

// dependencyContainer - контейнер для управления зависимостями
type dependencyContainer struct {
	// Сервисы доменного уровня
	productService productDomain.Product
	
	// Транспортный слой
	productAPI api.ProductInternalServiceServer
}

// newDependencyContainer - создает новый контейнер зависимостей
func newDependencyContainer(
	config *config,
	connections *connectionsContainer,
) (*dependencyContainer, error) {
	// Создаем репозиторий для работы с продуктами
	productRepository := productRepo.NewProductRepository(connections.db)
	
	// Создаем сервис для работы с продуктами
	productService := productDomain.NewProductService(productRepository)
	
	// Создаем API для работы с продуктами
	productAPI := transport.NewProductAPI(productService)
	
	return &dependencyContainer{
		productService: productService,
		productAPI:     productAPI,
	}, nil
}