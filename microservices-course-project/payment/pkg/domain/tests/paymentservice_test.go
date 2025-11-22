package tests

import (
	"testing"
	"time"
	"payment/pkg/domain/model"
	"payment/pkg/domain/service"
)

// MockPaymentRepository is a mock implementation of PaymentRepository for testing
type MockPaymentRepository struct {
	payments map[string]*model.Payment
}

func NewMockPaymentRepository() *MockPaymentRepository {
	return &MockPaymentRepository{
		payments: make(map[string]*model.Payment),
	}
}

func (r *MockPaymentRepository) Create(payment *model.Payment) error {
	r.payments[payment.ID] = payment
	return nil
}

func (r *MockPaymentRepository) GetByID(id string) (*model.Payment, error) {
	if payment, exists := r.payments[id]; exists {
		return payment, nil
	}
	return nil, nil
}

func (r *MockPaymentRepository) GetByOrderID(orderID string) ([]*model.Payment, error) {
	var payments []*model.Payment
	for _, payment := range r.payments {
		if payment.OrderID == orderID {
			payments = append(payments, payment)
		}
	}
	return payments, nil
}

func (r *MockPaymentRepository) Update(payment *model.Payment) error {
	r.payments[payment.ID] = payment
	return nil
}

func (r *MockPaymentRepository) List(limit, offset int) ([]*model.Payment, error) {
	// Simple implementation for testing
	var payments []*model.Payment
	for _, payment := range r.payments {
		payments = append(payments, payment)
	}
	return payments, nil
}

func TestPaymentService_CreatePayment(t *testing.T) {
	repo := NewMockPaymentRepository()
	service := service.NewPaymentService(repo)

	orderID := "order-123"
	amount := 100.50
	currency := "USD"
	method := "credit_card"

	payment, err := service.CreatePayment(orderID, amount, currency, method)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if payment.OrderID != orderID {
		t.Errorf("Expected order ID %s, got %s", orderID, payment.OrderID)
	}

	if payment.Amount != amount {
		t.Errorf("Expected amount %f, got %f", amount, payment.Amount)
	}

	if payment.Currency != currency {
		t.Errorf("Expected currency %s, got %s", currency, payment.Currency)
	}

	if payment.Method != model.PaymentMethod(method) {
		t.Errorf("Expected method %s, got %s", method, payment.Method)
	}

	if payment.Status != model.PaymentStatusPending {
		t.Errorf("Expected status %s, got %s", model.PaymentStatusPending, payment.Status)
	}
}

func TestPaymentService_ProcessPayment(t *testing.T) {
	repo := NewMockPaymentRepository()
	service := service.NewPaymentService(repo)

	// Create a payment first
	orderID := "order-123"
	amount := 100.50
	currency := "USD"
	method := "credit_card"

	payment, err := service.CreatePayment(orderID, amount, currency, method)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Process the payment
	processedPayment, err := service.ProcessPayment(payment.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if processedPayment.Status != model.PaymentStatusCompleted {
		t.Errorf("Expected status %s, got %s", model.PaymentStatusCompleted, processedPayment.Status)
	}

	// Check that the updated time is after the created time
	if !processedPayment.UpdatedAt.After(processedPayment.CreatedAt) {
		t.Error("Expected updated time to be after created time")
	}
}

func TestPaymentService_GetPayment(t *testing.T) {
	repo := NewMockPaymentRepository()
	service := service.NewPaymentService(repo)

	// Create a payment first
	orderID := "order-123"
	amount := 100.50
	currency := "USD"
	method := "credit_card"

	createdPayment, err := service.CreatePayment(orderID, amount, currency, method)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Retrieve the payment
	retrievedPayment, err := service.GetPayment(createdPayment.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if retrievedPayment.ID != createdPayment.ID {
		t.Errorf("Expected ID %s, got %s", createdPayment.ID, retrievedPayment.ID)
	}

	if retrievedPayment.OrderID != orderID {
		t.Errorf("Expected order ID %s, got %s", orderID, retrievedPayment.OrderID)
	}

	if retrievedPayment.Amount != amount {
		t.Errorf("Expected amount %f, got %f", amount, retrievedPayment.Amount)
	}

	if retrievedPayment.Currency != currency {
		t.Errorf("Expected currency %s, got %s", currency, retrievedPayment.Currency)
	}

	if retrievedPayment.Method != model.PaymentMethod(method) {
		t.Errorf("Expected method %s, got %s", method, retrievedPayment.Method)
	}
}

func TestPaymentService_UpdatePaymentStatus(t *testing.T) {
	repo := NewMockPaymentRepository()
	service := service.NewPaymentService(repo)

	// Create a payment first
	orderID := "order-123"
	amount := 100.50
	currency := "USD"
	method := "credit_card"

	payment, err := service.CreatePayment(orderID, amount, currency, method)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Update the payment status
	newStatus := model.PaymentStatusFailed
	err = service.UpdatePaymentStatus(payment.ID, newStatus)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Retrieve the payment to check the status
	updatedPayment, err := service.GetPayment(payment.ID)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if updatedPayment.Status != newStatus {
		t.Errorf("Expected status %s, got %s", newStatus, updatedPayment.Status)
	}

	// Check that the updated time is after the created time
	if !updatedPayment.UpdatedAt.After(updatedPayment.CreatedAt) {
		t.Error("Expected updated time to be after created time")
	}
}