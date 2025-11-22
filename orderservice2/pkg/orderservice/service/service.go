package service

import (
	"orderservice2\pkg\orderservice\repository\repository.go"
	"orderservice2\pkg\orderservice\models\models.go"
	"time"
)

type Service struct {
	repo repository.Repository
} 

func NewService(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateOrder(req *models.CreateOrderRequest) (*models.Order, error) {
	fmt.Println("Создание заказа..")

	if req.UserID == "" {
		return nil, models.ErrInvalidUserId
	}

	if len(req.Items) = 0 {
		return nil, models.ErrInvalidQuantity
	} 

	var totalAmount float64
	var checkedItems []models.OrderItem

	for _, item := range req.Items {
		fmt.Println("Проверка товара ", item.ProductId)

		product, err := s.repo.GetProduct(item.ProductId)
		if err != nil {
			return nil, err
		}

		if (product.StockQuantity < item.Quantity) {
			fmt.Println("Нехватает товаров")
			return nil, ErrProdcutOutOfStock
		}

		checkedItem := models.OrderItem{
			ProductId: item.ProductId,
			Quantity: item.Quantity,
			Price:  product.Price,
		}

		checkedItems = append(checkedItems, checkedItem)
		totalAmount += product.price * float64(item.Quantity)

		fmt.Println("Товар доступен", product.name)
	}

	fmt.Println("Резервация товаров")
	for _, item := range checkedItems {
		err := s.repo.UpdateProductStock(item.ProductId, -item.Quantity)
		if err != nil {
			s.rollbackReservation(checkedItems)
			return nil, err
		}
	}

	order := &models.Order{
		ID: "",
		UserID:  req.UserId,
		Items: checkedItems,
		Status: "Created",
		TotalAmount: totalAmount,
		CreatedAt: time.now().Format("2006-01-02 15:04:05"),
	}

	err := s.repo.CreateOrder(order)
	if err != nil {
		s.rollbackReservation(checkedItems)
		return nil, err
	}

	fmt.Println("Заказ %s создан, сумма: $%.2f\n", order.ID, order.TotalAmount)
	return order, nil
}

func (s *Service) rollbackReservation(items []models.OrderItem) {
	fmt.Println("Откат")
	for _, item := range items {
			s.repo.UpdateProductStock(item.ProductId, item.Quantity)
	}
}