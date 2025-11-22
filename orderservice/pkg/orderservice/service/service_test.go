package service

import (
	"orderService/pkg/orderservice/models"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockRepository - мок репозитория для тестирования
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) GetProduct(id string) (*models.Product, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Product), args.Error(1)
}

func (m *MockRepository) GetAllProducts() ([]models.Product, error) {
	args := m.Called()
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Product), args.Error(1)
}

func (m *MockRepository) UpdateProductStock(id string, quantity int) error {
	args := m.Called(id, quantity)
	return args.Error(0)
}

func (m *MockRepository) CreateOrder(order *models.Order) error {
	args := m.Called(order)
	return args.Error(0)
}

func (m *MockRepository) GetOrder(id string) (*models.Order, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.Order), args.Error(1)
}

func (m *MockRepository) GetUserOrders(userID string) ([]models.Order, error) {
	args := m.Called(userID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.Order), args.Error(1)
}

// TestCreateOrder_Success - тест успешного создания заказа
func TestCreateOrder_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	req := &models.CreateOrderRequest{
		UserID: "user-1",
		Items: []models.OrderItem{
			{ProductID: "product-1", Quantity: 2},
		},
	}

	product := &models.Product{
		ID:            "product-1",
		Name:          "Laptop",
		Price:         999.99,
		StockQuantity: 10,
	}

	expectedOrder := &models.Order{
		UserID: "user-1",
		Items: []models.OrderItem{
			{ProductID: "product-1", Quantity: 2, Price: 999.99},
		},
		Status:      "created",
		TotalAmount: 1999.98,
	}

	mockRepo.On("GetProduct", "product-1").Return(product, nil)
	mockRepo.On("UpdateProductStock", "product-1", -2).Return(nil)
	mockRepo.On("CreateOrder", mock.AnythingOfType("*models.Order")).Return(nil).Run(func(args mock.Arguments) {
		order := args.Get(0).(*models.Order)
		// Устанавливаем ID и CreatedAt как это делает реальный репозиторий
		if order.ID == "" {
			order.ID = "generated-id"
		}
		if order.CreatedAt.IsZero() {
			order.CreatedAt = time.Now()
		}
	})

	order, err := svc.CreateOrder(req)

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, expectedOrder.UserID, order.UserID)
	assert.Equal(t, expectedOrder.Status, order.Status)
	assert.InDelta(t, expectedOrder.TotalAmount, order.TotalAmount, 0.01)
	assert.Len(t, order.Items, 1)
	assert.Equal(t, "product-1", order.Items[0].ProductID)
	assert.Equal(t, 2, order.Items[0].Quantity)
	assert.Equal(t, 999.99, order.Items[0].Price)
	assert.NotEmpty(t, order.ID)
	assert.False(t, order.CreatedAt.IsZero())

	mockRepo.AssertExpectations(t)
}

// TestCreateOrder_MultipleItems - тест создания заказа с несколькими товарами
func TestCreateOrder_MultipleItems(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	req := &models.CreateOrderRequest{
		UserID: "user-1",
		Items: []models.OrderItem{
			{ProductID: "product-1", Quantity: 2},
			{ProductID: "product-2", Quantity: 3},
		},
	}

	product1 := &models.Product{
		ID:            "product-1",
		Name:          "Laptop",
		Price:         999.99,
		StockQuantity: 10,
	}

	product2 := &models.Product{
		ID:            "product-2",
		Name:          "Mouse",
		Price:         29.99,
		StockQuantity: 50,
	}

	expectedTotal := (999.99 * 2) + (29.99 * 3)

	mockRepo.On("GetProduct", "product-1").Return(product1, nil)
	mockRepo.On("GetProduct", "product-2").Return(product2, nil)
	mockRepo.On("UpdateProductStock", "product-1", -2).Return(nil)
	mockRepo.On("UpdateProductStock", "product-2", -3).Return(nil)
	mockRepo.On("CreateOrder", mock.AnythingOfType("*models.Order")).Return(nil)

	order, err := svc.CreateOrder(req)

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.InDelta(t, expectedTotal, order.TotalAmount, 0.01)
	assert.Len(t, order.Items, 2)

	mockRepo.AssertExpectations(t)
}

// TestCreateOrder_InsufficientStock - тест ошибки при недостаточном количестве товара
func TestCreateOrder_InsufficientStock(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	req := &models.CreateOrderRequest{
		UserID: "user-1",
		Items: []models.OrderItem{
			{ProductID: "product-1", Quantity: 100},
		},
	}

	product := &models.Product{
		ID:            "product-1",
		Name:          "Laptop",
		Price:         999.99,
		StockQuantity: 10,
	}

	mockRepo.On("GetProduct", "product-1").Return(product, nil)

	order, err := svc.CreateOrder(req)

	assert.Error(t, err)
	assert.Equal(t, models.ErrInsufficientStock, err)
	assert.Nil(t, order)
	mockRepo.AssertNotCalled(t, "UpdateProductStock")
	mockRepo.AssertNotCalled(t, "CreateOrder")
	mockRepo.AssertExpectations(t)
}

// TestCreateOrder_ProductNotFound - тест ошибки при несуществующем товаре
func TestCreateOrder_ProductNotFound(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	req := &models.CreateOrderRequest{
		UserID: "user-1",
		Items: []models.OrderItem{
			{ProductID: "non-existent", Quantity: 1},
		},
	}

	mockRepo.On("GetProduct", "non-existent").Return(nil, models.ErrProductNotFound)

	order, err := svc.CreateOrder(req)

	assert.Error(t, err)
	assert.Equal(t, models.ErrProductNotFound, err)
	assert.Nil(t, order)
	mockRepo.AssertNotCalled(t, "UpdateProductStock")
	mockRepo.AssertNotCalled(t, "CreateOrder")
	mockRepo.AssertExpectations(t)
}

// TestCreateOrder_InvalidUserID - тест валидации пустого user_id
func TestCreateOrder_InvalidUserID(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	req := &models.CreateOrderRequest{
		UserID: "",
		Items: []models.OrderItem{
			{ProductID: "product-1", Quantity: 1},
		},
	}

	order, err := svc.CreateOrder(req)

	assert.Error(t, err)
	assert.Equal(t, models.ErrInvalidUserID, err)
	assert.Nil(t, order)
	mockRepo.AssertNotCalled(t, "GetProduct")
	mockRepo.AssertNotCalled(t, "UpdateProductStock")
	mockRepo.AssertNotCalled(t, "CreateOrder")
}

// TestCreateOrder_EmptyItems - тест валидации пустого списка товаров
func TestCreateOrder_EmptyItems(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	req := &models.CreateOrderRequest{
		UserID: "user-1",
		Items:  []models.OrderItem{},
	}

	order, err := svc.CreateOrder(req)

	assert.Error(t, err)
	assert.Equal(t, models.ErrEmptyItems, err)
	assert.Nil(t, order)
	mockRepo.AssertNotCalled(t, "GetProduct")
}

// TestCreateOrder_InvalidProductID - тест валидации пустого product_id
func TestCreateOrder_InvalidProductID(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	req := &models.CreateOrderRequest{
		UserID: "user-1",
		Items: []models.OrderItem{
			{ProductID: "", Quantity: 1},
		},
	}

	order, err := svc.CreateOrder(req)

	assert.Error(t, err)
	assert.Equal(t, models.ErrInvalidProductID, err)
	assert.Nil(t, order)
	mockRepo.AssertNotCalled(t, "GetProduct")
}

// TestCreateOrder_InvalidQuantity - тест валидации невалидного количества
func TestCreateOrder_InvalidQuantity(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	testCases := []struct {
		name     string
		quantity int
	}{
		{"zero quantity", 0},
		{"negative quantity", -1},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			req := &models.CreateOrderRequest{
				UserID: "user-1",
				Items: []models.OrderItem{
					{ProductID: "product-1", Quantity: tc.quantity},
				},
			}

			order, err := svc.CreateOrder(req)

			assert.Error(t, err)
			assert.Equal(t, models.ErrInvalidQuantity, err)
			assert.Nil(t, order)
			mockRepo.AssertNotCalled(t, "GetProduct")
		})
	}
}

// TestCreateOrder_StockUpdateFailure - тест отката при ошибке обновления остатков
func TestCreateOrder_StockUpdateFailure(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	req := &models.CreateOrderRequest{
		UserID: "user-1",
		Items: []models.OrderItem{
			{ProductID: "product-1", Quantity: 2},
			{ProductID: "product-2", Quantity: 3},
		},
	}

	product1 := &models.Product{
		ID:            "product-1",
		Name:          "Laptop",
		Price:         999.99,
		StockQuantity: 10,
	}

	product2 := &models.Product{
		ID:            "product-2",
		Name:          "Mouse",
		Price:         29.99,
		StockQuantity: 50,
	}

	mockRepo.On("GetProduct", "product-1").Return(product1, nil)
	mockRepo.On("GetProduct", "product-2").Return(product2, nil)
	mockRepo.On("UpdateProductStock", "product-1", -2).Return(nil)
	mockRepo.On("UpdateProductStock", "product-2", -3).Return(models.ErrInsufficientStock)
	// Откат для product-1
	mockRepo.On("UpdateProductStock", "product-1", 2).Return(nil)

	order, err := svc.CreateOrder(req)

	assert.Error(t, err)
	assert.Equal(t, models.ErrInsufficientStock, err)
	assert.Nil(t, order)
	mockRepo.AssertNotCalled(t, "CreateOrder")
	mockRepo.AssertExpectations(t)
}

// TestCreateOrder_TotalAmountCalculation - тест корректного расчета общей суммы
func TestCreateOrder_TotalAmountCalculation(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	req := &models.CreateOrderRequest{
		UserID: "user-1",
		Items: []models.OrderItem{
			{ProductID: "product-1", Quantity: 3},
		},
	}

	product := &models.Product{
		ID:            "product-1",
		Name:          "Laptop",
		Price:         999.99,
		StockQuantity: 10,
	}

	expectedTotal := 999.99 * 3

	mockRepo.On("GetProduct", "product-1").Return(product, nil)
	mockRepo.On("UpdateProductStock", "product-1", -3).Return(nil)
	mockRepo.On("CreateOrder", mock.AnythingOfType("*models.Order")).Return(nil).Run(func(args mock.Arguments) {
		order := args.Get(0).(*models.Order)
		assert.InDelta(t, expectedTotal, order.TotalAmount, 0.01)
	})

	order, err := svc.CreateOrder(req)

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.InDelta(t, expectedTotal, order.TotalAmount, 0.01)
	mockRepo.AssertExpectations(t)
}

// TestCreateOrder_StockUpdateAfterCreation - тест обновления остатков после создания заказа
func TestCreateOrder_StockUpdateAfterCreation(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	req := &models.CreateOrderRequest{
		UserID: "user-1",
		Items: []models.OrderItem{
			{ProductID: "product-1", Quantity: 2},
		},
	}

	product := &models.Product{
		ID:            "product-1",
		Name:          "Laptop",
		Price:         999.99,
		StockQuantity: 10,
	}

	mockRepo.On("GetProduct", "product-1").Return(product, nil)
	mockRepo.On("UpdateProductStock", "product-1", -2).Return(nil)
	mockRepo.On("CreateOrder", mock.AnythingOfType("*models.Order")).Return(nil)

	order, err := svc.CreateOrder(req)

	assert.NoError(t, err)
	assert.NotNil(t, order)
	mockRepo.AssertCalled(t, "UpdateProductStock", "product-1", -2)
	mockRepo.AssertExpectations(t)
}

// TestGetOrder_Success - тест успешного получения заказа
func TestGetOrder_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	expectedOrder := &models.Order{
		ID:     "order-1",
		UserID: "user-1",
		Items: []models.OrderItem{
			{ProductID: "product-1", Quantity: 2, Price: 999.99},
		},
		Status:      "created",
		TotalAmount: 1999.98,
	}

	mockRepo.On("GetOrder", "order-1").Return(expectedOrder, nil)

	order, err := svc.GetOrder("order-1")

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.Equal(t, expectedOrder.ID, order.ID)
	assert.Equal(t, expectedOrder.UserID, order.UserID)
	assert.Equal(t, expectedOrder.Status, order.Status)
	assert.Equal(t, expectedOrder.TotalAmount, order.TotalAmount)
	assert.Len(t, order.Items, 1)
	mockRepo.AssertExpectations(t)
}

// TestGetOrder_NotFound - тест ошибки при несуществующем заказе
func TestGetOrder_NotFound(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	mockRepo.On("GetOrder", "non-existent").Return(nil, models.ErrOrderNotFound)

	order, err := svc.GetOrder("non-existent")

	assert.Error(t, err)
	assert.Equal(t, models.ErrOrderNotFound, err)
	assert.Nil(t, order)
	mockRepo.AssertExpectations(t)
}

// TestGetOrder_EmptyID - тест с пустым ID
func TestGetOrder_EmptyID(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	mockRepo.On("GetOrder", "").Return(nil, models.ErrOrderNotFound)

	order, err := svc.GetOrder("")

	assert.Error(t, err)
	assert.Nil(t, order)
	mockRepo.AssertExpectations(t)
}

// TestGetOrder_DataStructure - тест корректности структуры данных
func TestGetOrder_DataStructure(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	expectedOrder := &models.Order{
		ID:     "order-1",
		UserID: "user-1",
		Items: []models.OrderItem{
			{ProductID: "product-1", Quantity: 2, Price: 999.99},
			{ProductID: "product-2", Quantity: 1, Price: 29.99},
		},
		Status:      "created",
		TotalAmount: 2029.97,
	}

	mockRepo.On("GetOrder", "order-1").Return(expectedOrder, nil)

	order, err := svc.GetOrder("order-1")

	assert.NoError(t, err)
	assert.NotNil(t, order)
	assert.NotEmpty(t, order.ID)
	assert.NotEmpty(t, order.UserID)
	assert.NotEmpty(t, order.Status)
	assert.Greater(t, order.TotalAmount, 0.0)
	assert.NotNil(t, order.Items)
	assert.Len(t, order.Items, 2)
	for _, item := range order.Items {
		assert.NotEmpty(t, item.ProductID)
		assert.Greater(t, item.Quantity, 0)
		assert.Greater(t, item.Price, 0.0)
	}
	mockRepo.AssertExpectations(t)
}

// TestGetUserOrders_EmptyList - тест получения пустого списка для пользователя без заказов
func TestGetUserOrders_EmptyList(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	mockRepo.On("GetUserOrders", "user-without-orders").Return([]models.Order{}, nil)

	orders, err := svc.GetUserOrders("user-without-orders")

	assert.NoError(t, err)
	assert.NotNil(t, orders)
	assert.Empty(t, orders)
	mockRepo.AssertExpectations(t)
}

// TestGetUserOrders_Success - тест успешного получения заказов пользователя
func TestGetUserOrders_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	expectedOrders := []models.Order{
		{
			ID:     "order-1",
			UserID: "user-1",
			Items: []models.OrderItem{
				{ProductID: "product-1", Quantity: 1, Price: 999.99},
			},
			Status:      "created",
			TotalAmount: 999.99,
		},
		{
			ID:     "order-2",
			UserID: "user-1",
			Items: []models.OrderItem{
				{ProductID: "product-2", Quantity: 2, Price: 29.99},
			},
			Status:      "created",
			TotalAmount: 59.98,
		},
	}

	mockRepo.On("GetUserOrders", "user-1").Return(expectedOrders, nil)

	orders, err := svc.GetUserOrders("user-1")

	assert.NoError(t, err)
	assert.NotNil(t, orders)
	assert.Len(t, orders, 2)
	for _, order := range orders {
		assert.Equal(t, "user-1", order.UserID)
		assert.NotEmpty(t, order.ID)
		assert.NotEmpty(t, order.Status)
		assert.Greater(t, order.TotalAmount, 0.0)
	}
	mockRepo.AssertExpectations(t)
}

// TestGetUserOrders_UserIDFiltering - тест фильтрации заказов по user_id
func TestGetUserOrders_UserIDFiltering(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	expectedOrders := []models.Order{
		{
			ID:     "order-1",
			UserID: "user-1",
			Items: []models.OrderItem{
				{ProductID: "product-1", Quantity: 1, Price: 999.99},
			},
			Status:      "created",
			TotalAmount: 999.99,
		},
	}

	mockRepo.On("GetUserOrders", "user-1").Return(expectedOrders, nil)

	orders, err := svc.GetUserOrders("user-1")

	assert.NoError(t, err)
	assert.NotNil(t, orders)
	for _, order := range orders {
		assert.Equal(t, "user-1", order.UserID)
	}
	mockRepo.AssertExpectations(t)
}

// TestGetUserOrders_EmptyUserID - тест с пустым user_id
func TestGetUserOrders_EmptyUserID(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	mockRepo.On("GetUserOrders", "").Return([]models.Order{}, nil)

	orders, err := svc.GetUserOrders("")

	assert.NoError(t, err)
	assert.NotNil(t, orders)
	assert.Empty(t, orders)
	mockRepo.AssertExpectations(t)
}

// TestGetProduct_Success - тест успешного получения товара
func TestGetProduct_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	expectedProduct := &models.Product{
		ID:            "product-1",
		Name:          "Laptop",
		Price:         999.99,
		StockQuantity: 10,
	}

	mockRepo.On("GetProduct", "product-1").Return(expectedProduct, nil)

	product, err := svc.GetProduct("product-1")

	assert.NoError(t, err)
	assert.NotNil(t, product)
	assert.Equal(t, expectedProduct.ID, product.ID)
	assert.Equal(t, expectedProduct.Name, product.Name)
	assert.Equal(t, expectedProduct.Price, product.Price)
	assert.Equal(t, expectedProduct.StockQuantity, product.StockQuantity)
	mockRepo.AssertExpectations(t)
}

// TestGetProduct_NotFound - тест ошибки при несуществующем товаре
func TestGetProduct_NotFound(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	mockRepo.On("GetProduct", "non-existent").Return(nil, models.ErrProductNotFound)

	product, err := svc.GetProduct("non-existent")

	assert.Error(t, err)
	assert.Equal(t, models.ErrProductNotFound, err)
	assert.Nil(t, product)
	mockRepo.AssertExpectations(t)
}

// TestGetAllProducts_Success - тест успешного получения всех товаров
func TestGetAllProducts_Success(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	expectedProducts := []models.Product{
		{ID: "product-1", Name: "Laptop", Price: 999.99, StockQuantity: 10},
		{ID: "product-2", Name: "Mouse", Price: 29.99, StockQuantity: 50},
		{ID: "product-3", Name: "Keyboard", Price: 79.99, StockQuantity: 30},
	}

	mockRepo.On("GetAllProducts").Return(expectedProducts, nil)

	products, err := svc.GetAllProducts()

	assert.NoError(t, err)
	assert.NotNil(t, products)
	assert.Len(t, products, 3)
	for _, product := range products {
		assert.NotEmpty(t, product.ID)
		assert.NotEmpty(t, product.Name)
		assert.Greater(t, product.Price, 0.0)
		assert.GreaterOrEqual(t, product.StockQuantity, 0)
	}
	mockRepo.AssertExpectations(t)
}

// TestGetAllProducts_EmptyList - тест получения пустого списка товаров
func TestGetAllProducts_EmptyList(t *testing.T) {
	mockRepo := new(MockRepository)
	svc := NewService(mockRepo)

	mockRepo.On("GetAllProducts").Return([]models.Product{}, nil)

	products, err := svc.GetAllProducts()

	assert.NoError(t, err)
	assert.NotNil(t, products)
	assert.Empty(t, products)
	mockRepo.AssertExpectations(t)
}
