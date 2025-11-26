package main

import (
	"github.com/jmoiron/sqlx"

	"user/pkg/application"
	"user/pkg/domain/service"
	"user/pkg/infrastructure/repository"
)

func newDependencyContainer(
	_ *config,
	connContainer *connectionsContainer,
) (*dependencyContainer, error) {
	userRepo := repository.NewUserRepository(connContainer.db)

	eventDispatcher := &domainEventDispatcher{} 
	domainService := service.NewUserService(userRepo, eventDispatcher)

	appService := application.NewUserService(domainService)

	return &dependencyContainer{
		db:             connContainer.db,
		userRepository: userRepo,
		domainService:  domainService,
		appService:     appService,
	}, nil
}

type dependencyContainer struct {
	db             *sqlx.DB
	userRepository repository.UserRepository
	domainService  service.User
	appService     application.UserService
}

type domainEventDispatcher struct{}

func (d *domainEventDispatcher) Dispatch(event service.Event) error {
	// TODO: Добавить event dispatching реализацию
	return nil
}