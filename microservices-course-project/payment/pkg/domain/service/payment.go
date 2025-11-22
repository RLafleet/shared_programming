package service

import (
	"github.com/google/uuid"
	"time"
	"payment/pkg/domain/model"
)

// PaymentService handles payment business logic
type PaymentService struct {
	repo model.PaymentRepository
}

// NewPaymentService creates a new payment service
func NewPaymentService(repo model.PaymentRepository) *PaymentService {
	return &PaymentService{
		repo: repo,
	}
}

// CreatePayment creates a new payment
func (s *PaymentService) CreatePayment(orderID string, amount float64, currency string, method string) (*model.Payment, error) {
	payment := &model.Payment{
		ID:        uuid.New().String(),
		OrderID:   orderID,
		Amount:    amount,
		Currency:  currency,
		Status:    model.PaymentStatusPending,
		Method:    model.PaymentMethod(method),
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := s.repo.Create(payment)
	if err != nil {
		return nil, err
	}

	return payment, nil
}

// ProcessPayment processes a payment and updates its status
func (s *PaymentService) ProcessPayment(paymentID string) (*model.Payment, error) {
	payment, err := s.repo.GetByID(paymentID)
	if err != nil {
		return nil, err
	}

	// Simulate payment processing logic
	// In a real implementation, this would integrate with a payment provider
	payment.Status = model.PaymentStatusCompleted
	payment.UpdatedAt = time.Now()

	err = s.repo.Update(payment)
	if err != nil {
		return nil, err
	}

	return payment, nil
}

// GetPayment retrieves a payment by its ID
func (s *PaymentService) GetPayment(paymentID string) (*model.Payment, error) {
	return s.repo.GetByID(paymentID)
}

// ListPayments retrieves a list of payments
func (s *PaymentService) ListPayments(limit, offset int) ([]*model.Payment, error) {
	return s.repo.List(limit, offset)
}

// UpdatePaymentStatus updates the status of a payment
func (s *PaymentService) UpdatePaymentStatus(paymentID string, status model.PaymentStatus) error {
	payment, err := s.repo.GetByID(paymentID)
	if err != nil {
		return err
	}

	payment.Status = status
	payment.UpdatedAt = time.Now()

	return s.repo.Update(payment)
}