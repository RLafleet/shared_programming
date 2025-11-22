package models

import "errors"

var (
	ErrInvalidUserId = errors.New("Нужно указать ID клиента")
	ErrEmptyItmes	 = errors.New("Заказ не может быть пустым")
	ErrInvalidProductId = errors.New("У продукта должен быть id")
	ErrInvalidQuantity = errors.New("Количество должно быть больше 0")
	ErrProductNotFound = errors.New("Товар не найден")
	ErrProdcutOutOfStock = errors.New("Недостаточно товара на складе")
)