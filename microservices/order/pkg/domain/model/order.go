package model

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrOrderNotFound = errors.New("order not found")
	ErrItemNotFound  = errors.New("item not found")
)

type OrderStatus int

const (
	Open OrderStatus = iota
	Pending
	Paid
	Cancelled
)

type Order struct {
	ID         uuid.UUID
	CustomerID uuid.UUID
	Status     OrderStatus
	Items      []Item
	CreatedAt  time.Time
	UpdatedAt  time.Time
	DeletedAt  *time.Time
}

type Item struct {
	ID        uuid.UUID
	ProductID uuid.UUID
	Price     float64
}

type OrderRepository interface {
	NextID(ctx context.Context) (uuid.UUID, error)
	Store(ctx context.Context, order *Order) error
	Find(ctx context.Context, id uuid.UUID) (*Order, error)
	Delete(ctx context.Context, id uuid.UUID) error
}