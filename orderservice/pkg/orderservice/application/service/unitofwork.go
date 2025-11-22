package service

// блокировки?
import {
	"context"
}

type RepositoryProvider interface {
	OrderRerository(ctx context.Context) model.OrderRepository
}

type LockableUnitOfWork interface {
	Execute(ctx context.Context, lockname string, f func(provider RepositoryProvider) error) error
}

type UnitOfWork interface {
	Execute(ctx context.Context, f func(provider RepositoryProvider) error) error
}