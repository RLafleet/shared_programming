package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"product/pkg/domain/model"
)

type Event interface {
	Type() string
}

type EventDispatcher interface {
	Dispatch(ctx context.Context, event Event) error
}

type Product interface {
	CreateProduct(ctx context.Context, name string, price float64) (uuid.UUID, error)
	UpdateProduct(ctx context.Context, productID uuid.UUID, name string, price float64) error
	DeleteProduct(ctx context.Context, productID uuid.UUID) error
}

func NewProductService(repo model.ProductRepository, dispatcher EventDispatcher) Product {
	return &productService{
		repo:       repo,
		dispatcher: dispatcher,
	}
}

type productService struct {
	repo       model.ProductRepository
	dispatcher EventDispatcher
}


func (s *productService) checkIfProductNameExists(ctx context.Context, name string) error {
	_, err := s.repo.FindByName(ctx, name)
	if err != nil && !errors.Is(err, model.ErrProductNotFound) {
		return err
	}
	if err == nil {
		return model.ErrProductNameExists
	}
	return nil
}

func (s *productService) CreateProduct(ctx context.Context, name string, price float64) (uuid.UUID, error) {
	if err := s.checkIfProductNameExists(ctx, name); err != nil {
		return uuid.Nil, err
	}

	productID, err := s.repo.NextID(ctx)
	if err != nil {
		return uuid.Nil, err
	}

	currentTime := time.Now()
	product := &model.Product{
		ID:        productID,
		Name:      name,
		Price:     price,
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
	}

	if err := s.repo.Store(ctx, product); err != nil {
		return uuid.Nil, err
	}

	return productID, s.dispatcher.Dispatch(ctx, model.ProductCreated{
		ProductID: productID,
		Name:      name,
		Price:     price,
	})
}

func (s *productService) UpdateProduct(ctx context.Context, productID uuid.UUID, name string, price float64) error {
	product, err := s.repo.Find(ctx, productID)
	if err != nil {
		return err
	}

	if product.Name != name {
		existingProduct, err := s.repo.FindByName(ctx, name)
		if err != nil && !errors.Is(err, model.ErrProductNotFound) {
			return err
		}
		if err == nil && existingProduct.ID != productID {
			return model.ErrProductNameExists
		}
		product.Name = name
	}

	product.Price = price
	product.UpdatedAt = time.Now()

	if err := s.repo.Store(ctx, product); err != nil {
		return err
	}

	return s.dispatcher.Dispatch(ctx, model.ProductUpdated{
		ProductID: productID,
	})
}

func (s *productService) DeleteProduct(ctx context.Context, productID uuid.UUID) error {
	if err := s.repo.Delete(ctx, productID); err != nil {
		return err
	}

	return s.dispatcher.Dispatch(ctx, model.ProductDeleted{
		ProductID: productID,
	})
}