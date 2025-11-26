package main

import (
	"context"

	"github.com/jmoiron/sqlx"

	"notification/pkg/application"
	"notification/pkg/domain/service"
	"notification/pkg/infrastructure/repository"
)

func newDependencyContainer(
	_ *config,
	connContainer *connectionsContainer,
) (*dependencyContainer, error) {
	notificationRepo := repository.NewNotificationRepository(connContainer.db)

	eventDispatcher := &domainEventDispatcher{} 
	domainService := service.NewNotificationService(notificationRepo, eventDispatcher)

	appService := application.NewNotificationService(domainService)

	return &dependencyContainer{
		db:                    connContainer.db,
		notificationRepository: notificationRepo,
		domainService:          domainService,
		appService:             appService,
	}, nil
}

type dependencyContainer struct {
	db                     *sqlx.DB
	notificationRepository repository.NotificationRepository
	domainService          service.Notification
	appService             application.NotificationService
}

type domainEventDispatcher struct{}

func (d *domainEventDispatcher) Dispatch(ctx context.Context, event service.Event) error {
	// TODO: добавить event dispatch реализацию
	return nil
}