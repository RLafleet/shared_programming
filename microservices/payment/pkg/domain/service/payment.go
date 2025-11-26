package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"payment/pkg/domain/model"
)

var (
	ErrPaymentAlreadyProcessed = errors.New("payment has already been processed")
)

type Event interface {
	Type() string
}

type EventDispatcher interface {
	Dispatch(ctx context.Context, event Event) error
}

type Payment interface {
	CreateWallet(ctx context.Context, userID uuid.UUID, initialBalance float64) (uuid.UUID, error)
	InitiatePayment(ctx context.Context, orderID, userID uuid.UUID, amount float64) (uuid.UUID, error)
	ProcessPayment(ctx context.Context, paymentID uuid.UUID) error
}

func NewPaymentService(repo model.PaymentRepository, dispatcher EventDispatcher) Payment {
	return &paymentService{
		repo:       repo,
		dispatcher: dispatcher,
	}
}

type paymentService struct {
	repo       model.PaymentRepository
	dispatcher EventDispatcher
}

func (s *paymentService) CreateWallet(ctx context.Context, userID uuid.UUID, initialBalance float64) (uuid.UUID, error) {
	walletID, err := s.repo.NextID(ctx)
	if err != nil {
		return uuid.Nil, err
	}
	currentTime := time.Now()
	wallet := &model.Wallet{
		ID:        walletID,
		UserID:    userID,
		Balance:   initialBalance,
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
	}
	return walletID, s.repo.StoreWallet(ctx, wallet)
}

func (s *paymentService) InitiatePayment(ctx context.Context, orderID, userID uuid.UUID, amount float64) (uuid.UUID, error) {
	_, err := s.repo.FindWalletByUserID(ctx, userID)
	if err != nil {
		if errors.Is(err, model.ErrWalletNotFound) {
			return uuid.Nil, errors.New("user wallet not found")
		}
		return uuid.Nil, err
	}

	paymentID, err := s.repo.NextID(ctx)
	if err != nil {
		return uuid.Nil, err
	}

	currentTime := time.Now()
	payment := &model.Payment{
		ID:        paymentID,
		OrderID:   orderID,
		UserID:    userID,
		Amount:    amount,
		Status:    model.Pending,
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
	}

	if err := s.repo.StorePayment(ctx, payment); err != nil {
		return uuid.Nil, err
	}

	return paymentID, s.dispatcher.Dispatch(ctx, model.PaymentInitiated{
		PaymentID: paymentID,
		OrderID:   orderID,
		UserID:    userID,
		Amount:    amount,
	})
}

func (s *paymentService) ProcessPayment(ctx context.Context, paymentID uuid.UUID) error {
	payment, err := s.repo.FindPayment(ctx, paymentID)
	if err != nil {
		return err
	}

	if payment.Status != model.Pending {
		return ErrPaymentAlreadyProcessed
	}

	wallet, err := s.repo.FindWalletByUserID(ctx, payment.UserID)
	if err != nil {
		return err
	}

	if wallet.Balance < payment.Amount {
		reason := "insufficient funds"
		payment.Status = model.Failed
		payment.FailureReason = &reason
		payment.UpdatedAt = time.Now()
		if err := s.repo.StorePayment(ctx, payment); err != nil {
			return err
		}
		return s.dispatcher.Dispatch(ctx, model.PaymentFailed{
			PaymentID:     payment.ID,
			OrderID:       payment.OrderID,
			UserID:        payment.UserID,
			FailureReason: reason,
		})
	}

	wallet.Balance -= payment.Amount
	wallet.UpdatedAt = time.Now()
	if err := s.repo.StoreWallet(ctx, wallet); err != nil {
		return err
	}

	payment.Status = model.Completed
	payment.UpdatedAt = time.Now()
	if err := s.repo.StorePayment(ctx, payment); err != nil {
		return err
	}

	return s.dispatcher.Dispatch(ctx, model.PaymentCompleted{
		PaymentID: payment.ID,
		OrderID:   payment.OrderID,
		UserID:    payment.UserID,
	})
}