package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"order/pkg/domain/model"
	"order/pkg/domain/service"
)

type OrderService interface {
	CreateOrder(ctx context.Context, customerID uuid.UUID) (uuid.UUID, error)
	DeleteOrder(ctx context.Context, orderID uuid.UUID) error
	SetStatus(ctx context.Context, orderID uuid.UUID, status model.OrderStatus) error
	AddItem(ctx context.Context, orderID, productID uuid.UUID, price float64) (uuid.UUID, error)
	DeleteItem(ctx context.Context, orderID, itemID uuid.UUID) error
}

type orderService struct {
	domainService service.Order
}

func NewOrderService(domainService service.Order) OrderService {
	return &orderService{
		domainService: domainService,
	}
}

func (s *orderService) CreateOrder(ctx context.Context, customerID uuid.UUID) (uuid.UUID, error) {
	return s.domainService.CreateOrder(ctx, customerID)
}

func (s *orderService) DeleteOrder(ctx context.Context, orderID uuid.UUID) error {
	return s.domainService.DeleteOrder(ctx, orderID)
}

func (s *orderService) SetStatus(ctx context.Context, orderID uuid.UUID, status model.OrderStatus) error {
	return s.domainService.SetStatus(ctx, orderID, status)
}

func (s *orderService) AddItem(ctx context.Context, orderID, productID uuid.UUID, price float64) (uuid.UUID, error) {
	return s.domainService.AddItem(ctx, orderID, productID, price)
}

func (s *orderService) DeleteItem(ctx context.Context, orderID, itemID uuid.UUID) error {
	return s.domainService.DeleteItem(ctx, orderID, itemID)
}

func fromDomainOrder(domainOrder *model.Order) *Order {
	if domainOrder == nil {
		return nil
	}
	
	items := make([]Item, len(domainOrder.Items))
	for i, item := range domainOrder.Items {
		items[i] = Item{
			ID:        item.ID,
			ProductID: item.ProductID,
			Price:     item.Price,
		}
	}
	
	return &Order{
		ID:         domainOrder.ID,
		CustomerID: domainOrder.CustomerID,
		Status:     domainOrder.Status,
		Items:      items,
		CreatedAt:  domainOrder.CreatedAt,
		UpdatedAt:  domainOrder.UpdatedAt,
		DeletedAt:  domainOrder.DeletedAt,
	}
}

type Order struct {
	ID         uuid.UUID
	CustomerID uuid.UUID
	Status     model.OrderStatus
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