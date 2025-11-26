package transport

import (
	"context"

	"github.com/google/uuid"

	api "order/api/server/orderinternal"
	"order/pkg/application"
	"order/pkg/domain/model"
)

func NewInternalAPI(appService application.OrderService) api.OrderInternalServiceServer {
	return &internalAPI{
		appService: appService,
	}
}

type internalAPI struct {
	appService application.OrderService
}

func (i *internalAPI) Ping(_ context.Context, _ *api.PingRequest) (*api.PingResponse, error) {
	return &api.PingResponse{
		Message: "pong",
	}, nil
}

func (i *internalAPI) CreateOrder(ctx context.Context, req *api.CreateOrderRequest) (*api.CreateOrderResponse, error) {
	customerID, err := uuid.Parse(req.CustomerId)
	if err != nil {
		return nil, err
	}
	
	orderID, err := i.appService.CreateOrder(ctx, customerID)
	if err != nil {
		return nil, err
	}

	return &api.CreateOrderResponse{
		OrderId: orderID.String(),
	}, nil
}

func (i *internalAPI) DeleteOrder(ctx context.Context, req *api.DeleteOrderRequest) (*api.DeleteOrderResponse, error) {
	orderID, err := uuid.Parse(req.OrderId)
	if err != nil {
		return nil, err
	}
	
	err = i.appService.DeleteOrder(ctx, orderID)
	if err != nil {
		return nil, err
	}

	return &api.DeleteOrderResponse{}, nil
}

func (i *internalAPI) SetOrderStatus(ctx context.Context, req *api.SetOrderStatusRequest) (*api.SetOrderStatusResponse, error) {
	orderID, err := uuid.Parse(req.OrderId)
	if err != nil {
		return nil, err
	}
	
	// Convert status string to enum
	var status model.OrderStatus
	switch req.Status {
	case "created":
		status = model.Created
	case "confirmed":
		status = model.Confirmed
	case "shipped":
		status = model.Shipped
	case "delivered":
		status = model.Delivered
	case "cancelled":
		status = model.Cancelled
	default:
		// Default to created if unknown status
		status = model.Created
	}
	
	err = i.appService.SetStatus(ctx, orderID, status)
	if err != nil {
		return nil, err
	}

	return &api.SetOrderStatusResponse{}, nil
}

func (i *internalAPI) AddOrderItem(ctx context.Context, req *api.AddOrderItemRequest) (*api.AddOrderItemResponse, error) {
	orderID, err := uuid.Parse(req.OrderId)
	if err != nil {
		return nil, err
	}
	
	productID, err := uuid.Parse(req.ProductId)
	if err != nil {
		return nil, err
	}
	
	itemID, err := i.appService.AddItem(ctx, orderID, productID, req.Price)
	if err != nil {
		return nil, err
	}

	return &api.AddOrderItemResponse{
		ItemId: itemID.String(),
	}, nil
}

func (i *internalAPI) DeleteOrderItem(ctx context.Context, req *api.DeleteOrderItemRequest) (*api.DeleteOrderItemResponse, error) {
	orderID, err := uuid.Parse(req.OrderId)
	if err != nil {
		return nil, err
	}
	
	itemID, err := uuid.Parse(req.ItemId)
	if err != nil {
		return nil, err
	}
	
	err = i.appService.DeleteItem(ctx, orderID, itemID)
	if err != nil {
		return nil, err
	}

	return &api.DeleteOrderItemResponse{}, nil
}