package grpc

import (
	"context"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"orderService/api/proto/orderservicepb"
	"orderService/pkg/orderservice/models"
	"orderService/pkg/orderservice/service"
)

// Handler реализует gRPC интерфейс OrderService
type Handler struct {
	orderservicepb.UnimplementedOrderServiceServer
	service *service.Service
}

// NewHandler создает новый gRPC handler
func NewHandler(svc *service.Service) *Handler {
	return &Handler{
		service: svc,
	}
}

// CreateOrder создает новый заказ через gRPC
func (h *Handler) CreateOrder(ctx context.Context, req *orderservicepb.CreateOrderRequest) (*orderservicepb.CreateOrderResponse, error) {
	// Валидация запроса
	if err := h.validateCreateOrderRequest(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	// Преобразование gRPC запроса в доменную модель
	createReq := &models.CreateOrderRequest{
		UserID: req.UserId,
		Items:  make([]models.OrderItem, len(req.Items)),
	}

	for i, item := range req.Items {
		createReq.Items[i] = models.OrderItem{
			ProductID: item.ProductId,
			Quantity:  int(item.Quantity),
		}
	}

	// Вызов бизнес-логики
	order, err := h.service.CreateOrder(createReq)
	if err != nil {
		return nil, h.handleServiceError(err)
	}

	// Преобразование доменной модели в gRPC ответ
	return h.orderToCreateOrderResponse(order), nil
}

// GetOrder возвращает заказ по ID через gRPC
func (h *Handler) GetOrder(ctx context.Context, req *orderservicepb.GetOrderRequest) (*orderservicepb.GetOrderResponse, error) {
	// Валидация запроса
	if req.OrderId == "" {
		return nil, status.Error(codes.InvalidArgument, "order_id is required")
	}

	// Вызов бизнес-логики
	order, err := h.service.GetOrder(req.OrderId)
	if err != nil {
		return nil, h.handleServiceError(err)
	}

	// Преобразование доменной модели в gRPC ответ
	return h.orderToGetOrderResponse(order), nil
}

// GetUserOrders возвращает все заказы пользователя через gRPC
func (h *Handler) GetUserOrders(ctx context.Context, req *orderservicepb.GetUserOrdersRequest) (*orderservicepb.GetUserOrdersResponse, error) {
	// Валидация запроса
	if req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// Вызов бизнес-логики
	orders, err := h.service.GetUserOrders(req.UserId)
	if err != nil {
		return nil, h.handleServiceError(err)
	}

	// Преобразование доменных моделей в gRPC ответ
	response := &orderservicepb.GetUserOrdersResponse{
		Orders: make([]*orderservicepb.GetOrderResponse, len(orders)),
	}

	for i, order := range orders {
		response.Orders[i] = h.orderToGetOrderResponse(&order)
	}

	return response, nil
}

// GetProduct возвращает информацию о товаре через gRPC
func (h *Handler) GetProduct(ctx context.Context, req *orderservicepb.GetProductRequest) (*orderservicepb.GetProductResponse, error) {
	// Валидация запроса
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	// Вызов бизнес-логики
	product, err := h.service.GetProduct(req.ProductId)
	if err != nil {
		return nil, h.handleServiceError(err)
	}

	// Преобразование доменной модели в gRPC ответ
	return &orderservicepb.GetProductResponse{
		ProductId:    product.ID,
		Name:         product.Name,
		Price:        product.Price,
		StockQuantity: int32(product.StockQuantity),
	}, nil
}

// GetAllProducts возвращает список всех товаров через gRPC
func (h *Handler) GetAllProducts(ctx context.Context, req *orderservicepb.GetAllProductsRequest) (*orderservicepb.GetAllProductsResponse, error) {
	// Вызов бизнес-логики
	products, err := h.service.GetAllProducts()
	if err != nil {
		return nil, h.handleServiceError(err)
	}

	// Преобразование доменных моделей в gRPC ответ
	response := &orderservicepb.GetAllProductsResponse{
		Products: make([]*orderservicepb.GetProductResponse, len(products)),
	}

	for i, product := range products {
		response.Products[i] = &orderservicepb.GetProductResponse{
			ProductId:    product.ID,
			Name:         product.Name,
			Price:        product.Price,
			StockQuantity: int32(product.StockQuantity),
		}
	}

	return response, nil
}

// validateCreateOrderRequest валидирует запрос на создание заказа
func (h *Handler) validateCreateOrderRequest(req *orderservicepb.CreateOrderRequest) error {
	if req.UserId == "" {
		return models.ErrInvalidUserID
	}
	if len(req.Items) == 0 {
		return models.ErrEmptyItems
	}
	for _, item := range req.Items {
		if item.ProductId == "" {
			return models.ErrInvalidProductID
		}
		if item.Quantity <= 0 {
			return models.ErrInvalidQuantity
		}
	}
	return nil
}

// handleServiceError преобразует ошибки сервиса в gRPC статусы
func (h *Handler) handleServiceError(err error) error {
	switch err {
	case models.ErrInvalidUserID, models.ErrEmptyItems, models.ErrInvalidProductID, models.ErrInvalidQuantity:
		return status.Error(codes.InvalidArgument, err.Error())
	case models.ErrProductNotFound, models.ErrOrderNotFound:
		return status.Error(codes.NotFound, err.Error())
	case models.ErrInsufficientStock:
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, "internal server error")
	}
}

// orderToCreateOrderResponse преобразует доменную модель Order в CreateOrderResponse
func (h *Handler) orderToCreateOrderResponse(order *models.Order) *orderservicepb.CreateOrderResponse {
	items := make([]*orderservicepb.OrderItemResponse, len(order.Items))
	for i, item := range order.Items {
		items[i] = &orderservicepb.OrderItemResponse{
			ProductId: item.ProductID,
			Quantity:  int32(item.Quantity),
			Price:     item.Price,
		}
	}

	return &orderservicepb.CreateOrderResponse{
		OrderId:     order.ID,
		UserId:      order.UserID,
		Items:       items,
		Status:      order.Status,
		TotalAmount: order.TotalAmount,
		CreatedAt:   order.CreatedAt.Format(time.RFC3339),
	}
}

// orderToGetOrderResponse преобразует доменную модель Order в GetOrderResponse
func (h *Handler) orderToGetOrderResponse(order *models.Order) *orderservicepb.GetOrderResponse {
	items := make([]*orderservicepb.OrderItemResponse, len(order.Items))
	for i, item := range order.Items {
		items[i] = &orderservicepb.OrderItemResponse{
			ProductId: item.ProductID,
			Quantity:  int32(item.Quantity),
			Price:     item.Price,
		}
	}

	return &orderservicepb.GetOrderResponse{
		OrderId:     order.ID,
		UserId:      order.UserID,
		Items:       items,
		Status:      order.Status,
		TotalAmount: order.TotalAmount,
		CreatedAt:   order.CreatedAt.Format(time.RFC3339),
	}
}

