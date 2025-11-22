package service

import (
	"orderService/pkg/orderservice/models"
	"orderService/pkg/orderservice/repository"
)

// Service предоставляет бизнес-логику для работы с заказами
type Service struct {
	repo repository.Repository
}

// NewService создает новый сервис
func NewService(repo repository.Repository) *Service {
	return &Service{repo: repo}
}

// CreateOrder создает новый заказ с проверкой доступности товаров и резервированием
func (s *Service) CreateOrder(req *models.CreateOrderRequest) (*models.Order, error) {
	// Валидация входных данных
	if err := req.Validate(); err != nil {
		return nil, err
	}

	// Проверка доступности товаров и расчет общей суммы
	var totalAmount float64
	items := make([]models.OrderItem, 0, len(req.Items))

	for _, itemReq := range req.Items {
		// Получаем актуальную информацию о товаре
		product, err := s.repo.GetProduct(itemReq.ProductID)
		if err != nil {
			return nil, err
		}

		// Проверка достаточного количества товара
		if product.StockQuantity < itemReq.Quantity {
			return nil, models.ErrInsufficientStock
		}

		// Используем актуальную цену товара
		item := models.OrderItem{
			ProductID: itemReq.ProductID,
			Quantity:  itemReq.Quantity,
			Price:     product.Price,
		}
		items = append(items, item)

		// Расчет общей суммы
		totalAmount += product.Price * float64(itemReq.Quantity)
	}

	// Резервирование товаров на складе
	for _, item := range items {
		if err := s.repo.UpdateProductStock(item.ProductID, -item.Quantity); err != nil {
			// Если резервирование не удалось, откатываем уже зарезервированные товары
			s.rollbackReservation(items[:len(items)-1])
			return nil, err
		}
	}

	// Создание заказа
	order := &models.Order{
		UserID:      req.UserID,
		Items:       items,
		Status:      "created",
		TotalAmount: totalAmount,
	}

	if err := s.repo.CreateOrder(order); err != nil {
		// Если создание заказа не удалось, откатываем резервирование
		s.rollbackReservation(items)
		return nil, err
	}

	return order, nil
}

// rollbackReservation откатывает резервирование товаров
func (s *Service) rollbackReservation(items []models.OrderItem) {
	for _, item := range items {
		if err := s.repo.UpdateProductStock(item.ProductID, item.Quantity); err != nil {
			continue
		}
	}
}

// GetOrder возвращает заказ по ID
func (s *Service) GetOrder(orderID string) (*models.Order, error) {
	return s.repo.GetOrder(orderID)
}

// GetUserOrders возвращает все заказы пользователя
func (s *Service) GetUserOrders(userID string) ([]models.Order, error) {
	return s.repo.GetUserOrders(userID)
}

// GetProduct возвращает информацию о товаре
func (s *Service) GetProduct(productID string) (*models.Product, error) {
	return s.repo.GetProduct(productID)
}

// GetAllProducts возвращает все товары
func (s *Service) GetAllProducts() ([]models.Product, error) {
	return s.repo.GetAllProducts()
}
