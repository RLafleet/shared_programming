package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"product/pkg/domain/model"
	"product/pkg/domain/service"
)

type ProductService interface {
	CreateProduct(ctx context.Context, name string, price float64) (uuid.UUID, error)
	UpdateProduct(ctx context.Context, productID uuid.UUID, name string, price float64) error
	DeleteProduct(ctx context.Context, productID uuid.UUID) error
}

type productService struct {
	domainService service.Product
}

func NewProductService(domainService service.Product) ProductService {
	return &productService{
		domainService: domainService,
	}
}

func (s *productService) CreateProduct(ctx context.Context, name string, price float64) (uuid.UUID, error) {
	return s.domainService.CreateProduct(ctx, name, price)
}

func (s *productService) UpdateProduct(ctx context.Context, productID uuid.UUID, name string, price float64) error {
	return s.domainService.UpdateProduct(ctx, productID, name, price)
}

func (s *productService) DeleteProduct(ctx context.Context, productID uuid.UUID) error {
	return s.domainService.DeleteProduct(ctx, productID)
}

func fromDomainProduct(domainProduct *model.Product) *Product {
	if domainProduct == nil {
		return nil
	}
	
	return &Product{
		ID:        domainProduct.ID,
		Name:      domainProduct.Name,
		Price:     domainProduct.Price,
		CreatedAt: domainProduct.CreatedAt,
		UpdatedAt: domainProduct.UpdatedAt,
		DeletedAt: domainProduct.DeletedAt,
	}
}

type Product struct {
	ID        uuid.UUID
	Name      string
	Price     float64
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}