package models

import "errors"

var (
	ErrInvalidUserID     = errors.New("user_id is required")
	ErrEmptyItems        = errors.New("order must contain at least one item")
	ErrInvalidProductID  = errors.New("product_id is required for all items")
	ErrInvalidQuantity   = errors.New("quantity must be greater than 0")
	ErrProductNotFound   = errors.New("product not found")
	ErrInsufficientStock = errors.New("insufficient stock quantity")
	ErrOrderNotFound     = errors.New("order not found")
)
