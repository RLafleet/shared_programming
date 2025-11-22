package tests

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/bcrypt"

	"user/pkg/domain/model"
	"user/pkg/domain/service"
)

// testFixture - структура для тестового окружения
type testFixture struct {
	userService service.User
	repo        *mockUserRepository
}

// setup - функция для настройки тестового окружения
func setup() testFixture {
	repo := &mockUserRepository{store: make(map[uuid.UUID]*model.User)}
	userService := service.NewUserService(repo)

	return testFixture{
		userService: userService,
		repo:        repo,
	}
}

// TestUserService_CreateUser - тест создания пользователя
func TestUserService_CreateUser(t *testing.T) {
	// Подготавливаем тестовые данные
	email := "test@example.com"
	password := "password123"
	firstName := "John"
	lastName := "Doe"

	// Настраиваем тестовое окружение
	f := setup()

	// Выполняем тестируемую операцию
	user, err := f.userService.CreateUser(email, password, firstName, lastName)

	// Проверяем результаты
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, user.ID)
	assert.Equal(t, email, user.Email)
	assert.Equal(t, firstName, user.FirstName)
	assert.Equal(t, lastName, user.LastName)
	assert.NotEmpty(t, user.PasswordHash)
	
	// Проверяем, что пароль хэширован правильно
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	assert.NoError(t, err)
	
	// Проверяем, что пользователь был сохранен в репозитории
	storedUser, exists := f.repo.store[user.ID]
	assert.True(t, exists)
	assert.Equal(t, user, storedUser)
}

// TestUserService_CreateUser_InvalidEmail - тест создания пользователя с недопустимым email
func TestUserService_CreateUser_InvalidEmail(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()

	// Выполняем тестируемую операцию с недопустимым email
	_, err := f.userService.CreateUser("invalid-email", "password123", "John", "Doe")

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, model.ErrInvalidEmail, err)
}

// TestUserService_CreateUser_InvalidPassword - тест создания пользователя с недопустимым паролем
func TestUserService_CreateUser_InvalidPassword(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()

	// Выполняем тестируемую операцию с недопустимым паролем
	_, err := f.userService.CreateUser("test@example.com", "123", "John", "Doe")

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, model.ErrInvalidPassword, err)
}

// TestUserService_CreateUser_UserAlreadyExists - тест создания пользователя с уже существующим email
func TestUserService_CreateUser_UserAlreadyExists(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем пользователя с определенным email
	f.userService.CreateUser("test@example.com", "password123", "John", "Doe")

	// Пытаемся создать другого пользователя с тем же email
	_, err := f.userService.CreateUser("test@example.com", "password456", "Jane", "Smith")

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, model.ErrUserAlreadyExists, err)
}

// TestUserService_GetUser - тест получения информации о пользователе
func TestUserService_GetUser(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем пользователя для тестирования
	createdUser, _ := f.userService.CreateUser("test@example.com", "password123", "John", "Doe")

	// Выполняем тестируемую операцию
	user, err := f.userService.GetUser(createdUser.ID)

	// Проверяем результаты
	require.NoError(t, err)
	assert.Equal(t, createdUser, user)
}

// TestUserService_GetUser_NotFound - тест получения несуществующего пользователя
func TestUserService_GetUser_NotFound(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Генерируем случайный ID
	randomID := uuid.Must(uuid.NewV7())

	// Выполняем тестируемую операцию
	_, err := f.userService.GetUser(randomID)

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, model.ErrUserNotFound, err)
}

// TestUserService_UpdateUser - тест обновления информации о пользователе
func TestUserService_UpdateUser(t *testing.T) {
	// Подготавливаем тестовые данные
	newEmail := "updated@example.com"
	newFirstName := "Jane"
	newLastName := "Smith"

	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем пользователя для тестирования
	createdUser, _ := f.userService.CreateUser("test@example.com", "password123", "John", "Doe")
	
	// Подготавливаем данные для обновления
	emailPtr := &newEmail
	firstNamePtr := &newFirstName
	lastNamePtr := &newLastName

	// Выполняем тестируемую операцию
	err := f.userService.UpdateUser(createdUser.ID, emailPtr, firstNamePtr, lastNamePtr)

	// Проверяем результаты
	require.NoError(t, err)
	
	// Проверяем, что пользователь был обновлен в репозитории
	updatedUser, exists := f.repo.store[createdUser.ID]
	assert.True(t, exists)
	assert.Equal(t, newEmail, updatedUser.Email)
	assert.Equal(t, newFirstName, updatedUser.FirstName)
	assert.Equal(t, newLastName, updatedUser.LastName)
	assert.True(t, updatedUser.UpdatedAt.After(createdUser.UpdatedAt))
}

// TestUserService_DeleteUser - тест удаления пользователя
func TestUserService_DeleteUser(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем пользователя для тестирования
	createdUser, _ := f.userService.CreateUser("test@example.com", "password123", "John", "Doe")

	// Выполняем тестируемую операцию
	err := f.userService.DeleteUser(createdUser.ID)

	// Проверяем результаты
	require.NoError(t, err)
	
	// Проверяем, что пользователь был удален из репозитория
	_, exists := f.repo.store[createdUser.ID]
	assert.False(t, exists)
}

// TestUserService_AuthenticateUser - тест аутентификации пользователя
func TestUserService_AuthenticateUser(t *testing.T) {
	// Подготавливаем тестовые данные
	email := "test@example.com"
	password := "password123"

	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем пользователя для тестирования
	createdUser, _ := f.userService.CreateUser(email, password, "John", "Doe")

	// Выполняем тестируемую операцию
	user, err := f.userService.AuthenticateUser(email, password)

	// Проверяем результаты
	require.NoError(t, err)
	assert.Equal(t, createdUser, user)
}

// TestUserService_AuthenticateUser_InvalidCredentials - тест аутентификации пользователя с недопустимыми учетными данными
func TestUserService_AuthenticateUser_InvalidCredentials(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем пользователя для тестирования
	f.userService.CreateUser("test@example.com", "password123", "John", "Doe")

	// Выполняем тестируемую операцию с неверным паролем
	_, err := f.userService.AuthenticateUser("test@example.com", "wrongpassword")

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, service.ErrInvalidCredentials, err)
}

// mockUserRepository - mock реализация репозитория пользователей для тестирования
type mockUserRepository struct {
	store map[uuid.UUID]*model.User
}

// NextID - генерирует следующий уникальный идентификатор
func (m *mockUserRepository) NextID() (uuid.UUID, error) {
	return uuid.NewV7()
}

// Store - сохраняет пользователя в хранилище
func (m *mockUserRepository) Store(user *model.User) error {
	m.store[user.ID] = user
	return nil
}

// Find - находит пользователя по идентификатору
func (m *mockUserRepository) Find(id uuid.UUID) (*model.User, error) {
	if user, ok := m.store[id]; ok {
		return user, nil
	}
	return nil, model.ErrUserNotFound
}

// FindByEmail - находит пользователя по email
func (m *mockUserRepository) FindByEmail(email string) (*model.User, error) {
	for _, user := range m.store {
		if user.Email == email {
			return user, nil
		}
	}
	return nil, model.ErrUserNotFound
}

// Delete - удаляет пользователя по идентификатору
func (m *mockUserRepository) Delete(id uuid.UUID) error {
	if _, ok := m.store[id]; ok {
		delete(m.store, id)
		return nil
	}
	return model.ErrUserNotFound
}