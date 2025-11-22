package transport

import (
	"context"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	api "product/pkg/infrastructure/transport/productinternal"
	"product/pkg/domain/model"
	"product/pkg/domain/service"
)

// productAPI - реализация gRPC API для работы с продуктами
type productAPI struct {
	api.UnimplementedProductInternalServiceServer
	productService service.Product
}

// NewProductAPI - создает новый экземпляр gRPC API для продуктов
func NewProductAPI(productService service.Product) api.ProductInternalServiceServer {
	return &productAPI{
		productService: productService,
	}
}

// Ping - простой метод для проверки работоспособности сервиса
func (p *productAPI) Ping(ctx context.Context, req *api.PingRequest) (*api.PingResponse, error) {
	return &api.PingResponse{
		Message: "pong",
	}, nil
}

// CreateProduct - создает новый продукт
func (p *productAPI) CreateProduct(ctx context.Context, req *api.CreateProductRequest) (*api.CreateProductResponse, error) {
	// Проверяем входные параметры
	if req.Name == "" {
		return nil, status.Error(codes.InvalidArgument, "name is required")
	}

	// Создаем продукт через сервис
	product, err := p.productService.CreateProduct(req.Name, req.Description, req.Price, int(req.Quantity))
	if err != nil {
		if errors.Is(err, service.ErrInvalidName) {
			return nil, status.Error(codes.InvalidArgument, "invalid product name")
		}
		if errors.Is(err, model.ErrInvalidPrice) {
			return nil, status.Error(codes.InvalidArgument, "invalid price")
		}
		if errors.Is(err, model.ErrInvalidQuantity) {
			return nil, status.Error(codes.InvalidArgument, "invalid quantity")
		}
		return nil, status.Error(codes.Internal, "failed to create product")
	}

	// Возвращаем ответ
	return &api.CreateProductResponse{
		ProductId:   product.ID.String(),
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Quantity:    int32(product.Quantity),
	}, nil
}

// GetProduct - получает информацию о продукте
func (p *productAPI) GetProduct(ctx context.Context, req *api.GetProductRequest) (*api.GetProductResponse, error) {
	// Проверяем входные параметры
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	// Преобразуем строковый идентификатор продукта в UUID
	productID, err := uuid.Parse(req.ProductId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid product_id format")
	}

	// Получаем продукт через сервис
	product, err := p.productService.GetProduct(productID)
	if err != nil {
		if errors.Is(err, model.ErrProductNotFound) {
			return nil, status.Error(codes.NotFound, "product not found")
		}
		return nil, status.Error(codes.Internal, "failed to get product")
	}

	// Возвращаем ответ
	return &api.GetProductResponse{
		ProductId:   product.ID.String(),
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		Quantity:    int32(product.Quantity),
		CreatedAt:   product.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:   product.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, nil
}

// UpdateProduct - обновляет информацию о продукте
func (p *productAPI) UpdateProduct(ctx context.Context, req *api.UpdateProductRequest) (*api.UpdateProductResponse, error) {
	// Проверяем входные параметры
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	// Преобразуем строковый идентификатор продукта в UUID
	productID, err := uuid.Parse(req.ProductId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid product_id format")
	}

	// Подготавливаем параметры для обновления
	var name, description *string
	var price, quantity *int

	if req.Name != "" {
		name = &req.Name
	}
	if req.Description != "" {
		description = &req.Description
	}
	if req.Price != 0 {
		priceValue := int(req.Price)
		price = &priceValue
	}
	if req.Quantity != 0 {
		quantityValue := int(req.Quantity)
		quantity = &quantityValue
	}

	// Обновляем продукт через сервис
	err = p.productService.UpdateProduct(productID, name, description, price, quantity)
	if err != nil {
		if errors.Is(err, service.ErrInvalidName) {
			return nil, status.Error(codes.InvalidArgument, "invalid product name")
		}
		if errors.Is(err, model.ErrInvalidPrice) {
			return nil, status.Error(codes.InvalidArgument, "invalid price")
		}
		if errors.Is(err, model.ErrInvalidQuantity) {
			return nil, status.Error(codes.InvalidArgument, "invalid quantity")
		}
		if errors.Is(err, model.ErrProductNotFound) {
			return nil, status.Error(codes.NotFound, "product not found")
		}
		return nil, status.Error(codes.Internal, "failed to update product")
	}

	// Возвращаем ответ
	return &api.UpdateProductResponse{
		Success: true,
	}, nil
}

// DeleteProduct - удаляет продукт
func (p *productAPI) DeleteProduct(ctx context.Context, req *api.DeleteProductRequest) (*api.DeleteProductResponse, error) {
	// Проверяем входные параметры
	if req.ProductId == "" {
		return nil, status.Error(codes.InvalidArgument, "product_id is required")
	}

	// Преобразуем строковый идентификатор продукта в UUID
	productID, err := uuid.Parse(req.ProductId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid product_id format")
	}

	// Удаляем продукт через сервис
	err = p.productService.DeleteProduct(productID)
	if err != nil {
		if errors.Is(err, model.ErrProductNotFound) {
			return nil, status.Error(codes.NotFound, "product not found")
		}
		return nil, status.Error(codes.Internal, "failed to delete product")
	}

	// Возвращаем ответ
	return &api.DeleteProductResponse{
		Success: true,
	}, nil
}

// ListProducts - получает список продуктов
func (p *productAPI) ListProducts(ctx context.Context, req *api.ListProductsRequest) (*api.ListProductsResponse, error) {
	// Устанавливаем значения по умолчанию для пагинации
	page := int(req.Page)
	if page < 1 {
		page = 1
	}
	
	limit := int(req.Limit)
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	// Получаем список продуктов через сервис
	products, total, err := p.productService.ListProducts(page, limit)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list products")
	}

	// Преобразуем доменные модели в gRPC сообщения
	apiProducts := make([]*api.Product, len(products))
	for i, product := range products {
		apiProducts[i] = &api.Product{
			ProductId:   product.ID.String(),
			Name:        product.Name,
			Description: product.Description,
			Price:       product.Price,
			Quantity:    int32(product.Quantity),
			CreatedAt:   product.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			UpdatedAt:   product.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	// Возвращаем ответ
	return &api.ListProductsResponse{
		Products: apiProducts,
		Total:    int32(total),
		Page:     int32(page),
		Limit:    int32(limit),
	}, nil
}

// MakeLoggerServerInterceptor - создает интерцептор для логгирования запросов
func MakeLoggerServerInterceptor(logger *log.Logger) func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Логируем начало обработки запроса
		logger.WithField("method", info.FullMethod).Info("gRPC request started")

		// Обрабатываем запрос
		resp, err := handler(ctx, req)

		// Логируем завершение обработки запроса
		if err != nil {
			logger.WithField("method", info.FullMethod).WithError(err).Error("gRPC request failed")
		} else {
			logger.WithField("method", info.FullMethod).Info("gRPC request completed")
		}

		return resp, err
	}
}

// ErrorInterceptor - интерцептор для обработки ошибок
type ErrorInterceptor struct {
	Logger *log.Logger
}

// TranslateGRPCError - преобразует ошибки в gRPC формат
func (e ErrorInterceptor) TranslateGRPCError(err error) error {
	if err == nil {
		return nil
	}

	// Если ошибка уже в gRPC формате, возвращаем как есть
	if _, ok := status.FromError(err); ok {
		return err
	}

	// Логируем внутреннюю ошибку
	e.Logger.WithError(err).Error("Internal error occurred")

	// Возвращаем общую ошибку сервера
	return status.Error(codes.Internal, "internal server error")
}