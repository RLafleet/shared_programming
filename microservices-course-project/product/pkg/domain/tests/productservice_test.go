package tests

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"product/pkg/domain/model"
	"product/pkg/domain/service"
)

// testFixture - структура для тестового окружения
type testFixture struct {
	productService service.Product
	repo           *mockProductRepository
}

// setup - функция для настройки тестового окружения
func setup() testFixture {
	repo := &mockProductRepository{store: make(map[uuid.UUID]*model.Product)}
	productService := service.NewProductService(repo)

	return testFixture{
		productService: productService,
		repo:           repo,
	}
}

// TestProductService_CreateProduct - тест создания продукта
func TestProductService_CreateProduct(t *testing.T) {
	// Подготавливаем тестовые данные
	name := "Test Product"
	description := "Test Description"
	price := 99.99
	quantity := 10

	// Настраиваем тестовое окружение
	f := setup()

	// Выполняем тестируемую операцию
	product, err := f.productService.CreateProduct(name, description, price, quantity)

	// Проверяем результаты
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, product.ID)
	assert.Equal(t, name, product.Name)
	assert.Equal(t, description, product.Description)
	assert.Equal(t, price, product.Price)
	assert.Equal(t, quantity, product.Quantity)
	
	// Проверяем, что продукт был сохранен в репозитории
	storedProduct, exists := f.repo.store[product.ID]
	assert.True(t, exists)
	assert.Equal(t, product, storedProduct)
}

// TestProductService_CreateProduct_InvalidName - тест создания продукта с недопустимым названием
func TestProductService_CreateProduct_InvalidName(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()

	// Выполняем тестируемую операцию с пустым названием
	_, err := f.productService.CreateProduct("", "Test Description", 99.99, 10)

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, service.ErrInvalidName, err)
}

// TestProductService_CreateProduct_InvalidPrice - тест создания продукта с недопустимой ценой
func TestProductService_CreateProduct_InvalidPrice(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()

	// Выполняем тестируемую операцию с отрицательной ценой
	_, err := f.productService.CreateProduct("Test Product", "Test Description", -10.0, 10)

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, model.ErrInvalidPrice, err)
}

// TestProductService_GetProduct - тест получения информации о продукте
func TestProductService_GetProduct(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем продукт для тестирования
	createdProduct, _ := f.productService.CreateProduct("Test Product", "Test Description", 99.99, 10)

	// Выполняем тестируемую операцию
	product, err := f.productService.GetProduct(createdProduct.ID)

	// Проверяем результаты
	require.NoError(t, err)
	assert.Equal(t, createdProduct, product)
}

// TestProductService_GetProduct_NotFound - тест получения несуществующего продукта
func TestProductService_GetProduct_NotFound(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Генерируем случайный ID
	randomID := uuid.Must(uuid.NewV7())

	// Выполняем тестируемую операцию
	_, err := f.productService.GetProduct(randomID)

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, model.ErrProductNotFound, err)
}

// TestProductService_UpdateProduct - тест обновления информации о продукте
func TestProductService_UpdateProduct(t *testing.T) {
	// Подготавливаем тестовые данные
	newName := "Updated Product"
	newDescription := "Updated Description"
	newPrice := 199.99
	newQuantity := 20

	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем продукт для тестирования
	createdProduct, _ := f.productService.CreateProduct("Test Product", "Test Description", 99.99, 10)
	
	// Подготавливаем данные для обновления
	namePtr := &newName
	descriptionPtr := &newDescription
	pricePtr := &newPrice
	quantityPtr := &newQuantity

	// Выполняем тестируемую операцию
	err := f.productService.UpdateProduct(createdProduct.ID, namePtr, descriptionPtr, &pricePtr, &quantityPtr)

	// Проверяем результаты
	require.NoError(t, err)
	
	// Проверяем, что продукт был обновлен в репозитории
	updatedProduct, exists := f.repo.store[createdProduct.ID]
	assert.True(t, exists)
	assert.Equal(t, newName, updatedProduct.Name)
	assert.Equal(t, newDescription, updatedProduct.Description)
	assert.Equal(t, newPrice, updatedProduct.Price)
	assert.Equal(t, newQuantity, updatedProduct.Quantity)
	assert.True(t, updatedProduct.UpdatedAt.After(createdProduct.UpdatedAt))
}

// TestProductService_DeleteProduct - тест удаления продукта
func TestProductService_DeleteProduct(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем продукт для тестирования
	createdProduct, _ := f.productService.CreateProduct("Test Product", "Test Description", 99.99, 10)

	// Выполняем тестируемую операцию
	err := f.productService.DeleteProduct(createdProduct.ID)

	// Проверяем результаты
	require.NoError(t, err)
	
	// Проверяем, что продукт был удален из репозитория
	_, exists := f.repo.store[createdProduct.ID]
	assert.False(t, exists)
}

// TestProductService_ListProducts - тест получения списка продуктов
func TestProductService_ListProducts(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем несколько продуктов для тестирования
	f.productService.CreateProduct("Product 1", "Description 1", 99.99, 10)
	f.productService.CreateProduct("Product 2", "Description 2", 199.99, 20)
	f.productService.CreateProduct("Product 3", "Description 3", 299.99, 30)

	// Выполняем тестируемую операцию
	products, total, err := f.productService.ListProducts(1, 10)

	// Проверяем результаты
	require.NoError(t, err)
	assert.Len(t, products, 3)
	assert.Equal(t, 3, total)
}

// mockProductRepository - mock реализация репозитория продуктов для тестирования
type mockProductRepository struct {
	store map[uuid.UUID]*model.Product
}

// NextID - генерирует следующий уникальный идентификатор
func (m *mockProductRepository) NextID() (uuid.UUID, error) {
	return uuid.NewV7()
}

// Store - сохраняет продукт в хранилище
func (m *mockProductRepository) Store(product *model.Product) error {
	m.store[product.ID] = product
	return nil
}

// Find - находит продукт по идентификатору
func (m *mockProductRepository) Find(id uuid.UUID) (*model.Product, error) {
	if product, ok := m.store[id]; ok {
		return product, nil
	}
	return nil, model.ErrProductNotFound
}

// Delete - удаляет продукт по идентификатору
func (m *mockProductRepository) Delete(id uuid.UUID) error {
	if _, ok := m.store[id]; ok {
		delete(m.store, id)
		return nil
	}
	return model.ErrProductNotFound
}

// List - получает список продуктов с пагинацией
func (m *mockProductRepository) List(page, limit int) ([]*model.Product, int, error) {
	var products []*model.Product
	for _, product := range m.store {
		products = append(products, product)
	}
	
	// Простая пагинация для тестов
	start := (page - 1) * limit
	end := start + limit
	if start > len(products) {
		return []*model.Product{}, len(products), nil
	}
	if end > len(products) {
		end = len(products)
	}
	
	return products[start:end], len(products), nil
}

// FindByName - находит продукты по названию
func (m *mockProductRepository) FindByName(name string) ([]*model.Product, error) {
	var products []*model.Product
	for _, product := range m.store {
		if product.Name == name {
			products = append(products, product)
		}
	}
	return products, nil
}