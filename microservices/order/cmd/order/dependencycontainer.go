package main

import (
	"github.com/jmoiron/sqlx"

	"order/pkg/application"
	"order/pkg/domain/service"
	"order/pkg/infrastructure/repository"
)

func newDependencyContainer(
	_ *config,
	connContainer *connectionsContainer,
) (*dependencyContainer, error) {
	orderRepo := repository.NewOrderRepository(connContainer.db)

	eventDispatcher := &domainEventDispatcher{} 
	domainService := service.NewOrderService(orderRepo, eventDispatcher)

	appService := application.NewOrderService(domainService)

	return &dependencyContainer{
		db:             connContainer.db,
		orderRepository: orderRepo,
		domainService:  domainService,
		appService:     appService,
	}, nil
}

type dependencyContainer struct {
	db             *sqlx.DB
	orderRepository repository.OrderRepository
	domainService  service.Order
	appService     application.OrderService
}

type domainEventDispatcher struct{}

func (d *domainEventDispatcher) Dispatch(event service.Event) error {
	// TODO: Добавить event dispatching реализацию
	return nil
}