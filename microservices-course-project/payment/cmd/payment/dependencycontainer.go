package main

import (
	"database/sql"
	"payment/pkg/domain/service"
	"payment/pkg/infrastructure/repository"
)

// Container holds all dependencies
type Container struct {
	PaymentService *service.PaymentService
}

// NewContainer creates a new dependency container
func NewContainer(db *sql.DB) *Container {
	// Create repositories
	paymentRepo := repository.NewMySQLPaymentRepository(db)

	// Create services
	paymentService := service.NewPaymentService(paymentRepo)

	return &Container{
		PaymentService: paymentService,
	}
}