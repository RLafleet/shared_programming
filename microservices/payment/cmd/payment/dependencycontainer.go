package main

import (
	"context"

	"github.com/jmoiron/sqlx"
	"github.com/sirupsen/logrus"

	"payment/pkg/application"
	"payment/pkg/domain/service"
	"payment/pkg/infrastructure/integrationevent"
	"payment/pkg/infrastructure/repository"
)

func newDependencyContainer(
	config *config,
	connContainer *connectionsContainer,
	logger *logrus.Logger, 
) (*dependencyContainer, error) {
	paymentRepo := repository.NewPaymentRepository(connContainer.db)

	eventPublisher := integrationevent.NewEventPublisher(
		"payment_events",
		"payment.event",
	)

	eventDispatcher := &domainEventDispatcher{
		publisher: eventPublisher,
	}
	
	domainService := service.NewPaymentService(paymentRepo, eventDispatcher)

	appService := application.NewPaymentService(domainService)

	return &dependencyContainer{
		db:                connContainer.db,
		paymentRepository: paymentRepo,
		domainService:     domainService,
		appService:        appService,
		eventPublisher:    eventPublisher,
	}, nil
}

type dependencyContainer struct {
	db                *sqlx.DB
	paymentRepository repository.PaymentRepository
	domainService     service.Payment
	appService        application.PaymentService
	eventPublisher    *integrationevent.EventPublisher
}

type domainEventDispatcher struct {
	publisher *integrationevent.EventPublisher
}

func (d *domainEventDispatcher) Dispatch(event service.Event) error {
	return d.publisher.Publish(context.Background(), event)
}