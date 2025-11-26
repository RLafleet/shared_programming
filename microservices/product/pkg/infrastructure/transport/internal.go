package transport

import (
	"context"

	"github.com/google/uuid"

	api "product/api/server/productinternal"
	"product/pkg/application"
)

func NewInternalAPI(appService application.ProductService) api.ProductInternalServiceServer {
	return &internalAPI{
		appService: appService,
	}
}

type internalAPI struct {
	appService application.ProductService
}

func (i *internalAPI) Ping(_ context.Context, _ *api.PingRequest) (*api.PingResponse, error) {
	return &api.PingResponse{
		Message: "pong",
	}, nil
}

func (i *internalAPI) CreateProduct(ctx context.Context, req *api.CreateProductRequest) (*api.CreateProductResponse, error) {
	productID, err := i.appService.CreateProduct(ctx, req.Name, req.Price)
	if err != nil {
		return nil, err
	}

	return &api.CreateProductResponse{
		ProductId: productID.String(),
	}, nil
}

func (i *internalAPI) UpdateProduct(ctx context.Context, req *api.UpdateProductRequest) (*api.UpdateProductResponse, error) {
	productID, err := uuid.Parse(req.ProductId)
	if err != nil {
		return nil, err
	}
	
	err = i.appService.UpdateProduct(ctx, productID, req.Name, req.Price)
	if err != nil {
		return nil, err
	}

	return &api.UpdateProductResponse{}, nil
}

func (i *internalAPI) DeleteProduct(ctx context.Context, req *api.DeleteProductRequest) (*api.DeleteProductResponse, error) {
	productID, err := uuid.Parse(req.ProductId)
	if err != nil {
		return nil, err
	}
	
	err = i.appService.DeleteProduct(ctx, productID)
	if err != nil {
		return nil, err
	}

	return &api.DeleteProductResponse{}, nil
}