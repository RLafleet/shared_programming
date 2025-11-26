package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"payment/pkg/domain/model"
	"payment/pkg/domain/service"
)

type PaymentService interface {
	CreateWallet(ctx context.Context, userID uuid.UUID, initialBalance float64) (uuid.UUID, error)
	InitiatePayment(ctx context.Context, orderID, userID uuid.UUID, amount float64) (uuid.UUID, error)
	ProcessPayment(ctx context.Context, paymentID uuid.UUID) error
}

type paymentService struct {
	domainService service.Payment
}

func NewPaymentService(domainService service.Payment) PaymentService {
	return &paymentService{
		domainService: domainService,
	}
}

func (s *paymentService) CreateWallet(ctx context.Context, userID uuid.UUID, initialBalance float64) (uuid.UUID, error) {
	return s.domainService.CreateWallet(ctx, userID, initialBalance)
}

func (s *paymentService) InitiatePayment(ctx context.Context, orderID, userID uuid.UUID, amount float64) (uuid.UUID, error) {
	return s.domainService.InitiatePayment(ctx, orderID, userID, amount)
}

func (s *paymentService) ProcessPayment(ctx context.Context, paymentID uuid.UUID) error {
	return s.domainService.ProcessPayment(ctx, paymentID)
}

func fromDomainPayment(domainPayment *model.Payment) *Payment {
	if domainPayment == nil {
		return nil
	}
	
	return &Payment{
		ID:            domainPayment.ID,
		OrderID:       domainPayment.OrderID,
		UserID:        domainPayment.UserID,
		Amount:        domainPayment.Amount,
		Status:        domainPayment.Status,
		FailureReason: domainPayment.FailureReason,
		CreatedAt:     domainPayment.CreatedAt,
		UpdatedAt:     domainPayment.UpdatedAt,
	}
}

func fromDomainWallet(domainWallet *model.Wallet) *Wallet {
	if domainWallet == nil {
		return nil
	}
	
	return &Wallet{
		ID:        domainWallet.ID,
		UserID:    domainWallet.UserID,
		Balance:   domainWallet.Balance,
		CreatedAt: domainWallet.CreatedAt,
		UpdatedAt: domainWallet.UpdatedAt,
	}
}

type Payment struct {
	ID            uuid.UUID
	OrderID       uuid.UUID
	UserID        uuid.UUID
	Amount        float64
	Status        model.PaymentStatus
	FailureReason *string
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type Wallet struct {
	ID        uuid.UUID
	UserID    uuid.UUID
	Balance   float64
	CreatedAt time.Time
	UpdatedAt time.Time
}