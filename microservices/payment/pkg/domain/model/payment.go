package model

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrPaymentNotFound = errors.New("payment not found")
	ErrWalletNotFound  = errors.New("wallet not found")
)

type PaymentStatus int

const (
	Pending PaymentStatus = iota
	Completed
	Failed
)

type Payment struct {
	ID            uuid.UUID
	OrderID       uuid.UUID
	UserID        uuid.UUID
	Amount        float64
	Status        PaymentStatus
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

type PaymentRepository interface {
	NextID(ctx context.Context) (uuid.UUID, error)
	StorePayment(ctx context.Context, payment *Payment) error
	FindPayment(ctx context.Context, id uuid.UUID) (*Payment, error)
	StoreWallet(ctx context.Context, wallet *Wallet) error
	FindWalletByUserID(ctx context.Context, userID uuid.UUID) (*Wallet, error)
}