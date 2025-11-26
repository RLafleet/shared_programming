package main

import (
	"github.com/jmoiron/sqlx"

	"product/pkg/application"
	"product/pkg/domain/service"
	"product/pkg/infrastructure/repository"
)

func newDependencyContainer(
	_ *config,
	connContainer *connectionsContainer,
) (*dependencyContainer, error) {
	productRepo := repository.NewProductRepository(connContainer.db)

	eventDispatcher := &domainEventDispatcher{} 
	domainService := service.NewProductService(productRepo, eventDispatcher)

	appService := application.NewProductService(domainService)

	return &dependencyContainer{
		db:             connContainer.db,
		productRepository: productRepo,
		domainService:  domainService,
		appService:     appService,
	}, nil
}

type dependencyContainer struct {
	db             *sqlx.DB
	productRepository repository.ProductRepository
	domainService  service.Product
	appService     application.ProductService
}

type domainEventDispatcher struct{}

func (d *domainEventDispatcher) Dispatch(event service.Event) error {
	// TODO: Добавить event dispatching реализацию
	return nil
}