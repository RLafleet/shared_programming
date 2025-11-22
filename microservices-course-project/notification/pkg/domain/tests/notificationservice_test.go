package tests

import (
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"notification/pkg/domain/model"
	"notification/pkg/domain/service"
)

// testFixture - структура для тестового окружения
type testFixture struct {
	notificationService service.Notification
	repo                *mockNotificationRepository
}

// setup - функция для настройки тестового окружения
func setup() testFixture {
	repo := &mockNotificationRepository{store: make(map[uuid.UUID]*model.Notification)}
	notificationService := service.NewNotificationService(repo)

	return testFixture{
		notificationService: notificationService,
		repo:                repo,
	}
}

// TestNotificationService_SendNotification - тест отправки уведомления
func TestNotificationService_SendNotification(t *testing.T) {
	// Подготавливаем тестовые данные
	recipient := "test@example.com"
	subject := "Test Subject"
	content := "Test Content"
	notificationType := model.Email

	// Настраиваем тестовое окружение
	f := setup()

	// Выполняем тестируемую операцию
	notification, err := f.notificationService.SendNotification(recipient, subject, content, notificationType)

	// Проверяем результаты
	require.NoError(t, err)
	assert.NotEqual(t, uuid.Nil, notification.ID)
	assert.Equal(t, recipient, notification.Recipient)
	assert.Equal(t, subject, notification.Subject)
	assert.Equal(t, content, notification.Content)
	assert.Equal(t, notificationType, notification.Type)
	assert.Equal(t, model.Pending, notification.Status)
	
	// Проверяем, что уведомление было сохранено в репозитории
	storedNotification, exists := f.repo.store[notification.ID]
	assert.True(t, exists)
	assert.Equal(t, notification, storedNotification)
}

// TestNotificationService_SendNotification_InvalidRecipient - тест отправки уведомления с недопустимым получателем
func TestNotificationService_SendNotification_InvalidRecipient(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()

	// Выполняем тестируемую операцию с пустым получателем
	_, err := f.notificationService.SendNotification("", "Test Subject", "Test Content", model.Email)

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, model.ErrInvalidRecipient, err)
}

// TestNotificationService_SendNotification_InvalidContent - тест отправки уведомления с недопустимым содержанием
func TestNotificationService_SendNotification_InvalidContent(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()

	// Выполняем тестируемую операцию с пустым содержанием
	_, err := f.notificationService.SendNotification("test@example.com", "Test Subject", "", model.Email)

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, model.ErrInvalidContent, err)
}

// TestNotificationService_SendNotification_InvalidType - тест отправки уведомления с недопустимым типом
func TestNotificationService_SendNotification_InvalidType(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()

	// Выполняем тестируемую операцию с недопустимым типом
	_, err := f.notificationService.SendNotification("test@example.com", "Test Subject", "Test Content", "invalid")

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, model.ErrInvalidType, err)
}

// TestNotificationService_GetNotification - тест получения информации об уведомлении
func TestNotificationService_GetNotification(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем уведомление для тестирования
	createdNotification, _ := f.notificationService.SendNotification("test@example.com", "Test Subject", "Test Content", model.Email)

	// Выполняем тестируемую операцию
	notification, err := f.notificationService.GetNotification(createdNotification.ID)

	// Проверяем результаты
	require.NoError(t, err)
	assert.Equal(t, createdNotification, notification)
}

// TestNotificationService_GetNotification_NotFound - тест получения несуществующего уведомления
func TestNotificationService_GetNotification_NotFound(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Генерируем случайный ID
	randomID := uuid.Must(uuid.NewV7())

	// Выполняем тестируемую операцию
	_, err := f.notificationService.GetNotification(randomID)

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, model.ErrNotificationNotFound, err)
}

// TestNotificationService_ListNotifications - тест получения списка уведомлений
func TestNotificationService_ListNotifications(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем несколько уведомлений для тестирования
	f.notificationService.SendNotification("test1@example.com", "Subject 1", "Content 1", model.Email)
	f.notificationService.SendNotification("test2@example.com", "Subject 2", "Content 2", model.SMS)
	f.notificationService.SendNotification("test3@example.com", "Subject 3", "Content 3", model.Push)

	// Выполняем тестируемую операцию
	notifications, total, err := f.notificationService.ListNotifications(1, 10, nil)

	// Проверяем результаты
	require.NoError(t, err)
	assert.Len(t, notifications, 3)
	assert.Equal(t, 3, total)
}

// TestNotificationService_UpdateNotificationStatus - тест обновления статуса уведомления
func TestNotificationService_UpdateNotificationStatus(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем уведомление для тестирования
	createdNotification, _ := f.notificationService.SendNotification("test@example.com", "Test Subject", "Test Content", model.Email)
	
	// Сохраняем время до обновления
	timeBeforeUpdate := time.Now()

	// Выполняем тестируемую операцию
	err := f.notificationService.UpdateNotificationStatus(createdNotification.ID, model.Sent)

	// Проверяем результаты
	require.NoError(t, err)
	
	// Проверяем, что статус уведомления был обновлен в репозитории
	updatedNotification, exists := f.repo.store[createdNotification.ID]
	assert.True(t, exists)
	assert.Equal(t, model.Sent, updatedNotification.Status)
	assert.NotNil(t, updatedNotification.SentAt)
	assert.True(t, updatedNotification.SentAt.After(timeBeforeUpdate) || updatedNotification.SentAt.Equal(timeBeforeUpdate))
}

// TestNotificationService_UpdateNotificationStatus_AlreadySent - тест обновления статуса уже отправленного уведомления
func TestNotificationService_UpdateNotificationStatus_AlreadySent(t *testing.T) {
	// Настраиваем тестовое окружение
	f := setup()
	
	// Создаем уведомление и устанавливаем ему статус "отправлено"
	createdNotification, _ := f.notificationService.SendNotification("test@example.com", "Test Subject", "Test Content", model.Email)
	f.notificationService.UpdateNotificationStatus(createdNotification.ID, model.Sent)

	// Пытаемся изменить статус уже отправленного уведомления
	err := f.notificationService.UpdateNotificationStatus(createdNotification.ID, model.Pending)

	// Проверяем результаты
	require.Error(t, err)
	assert.Equal(t, service.ErrNotificationAlreadySent, err)
}

// mockNotificationRepository - mock реализация репозитория уведомлений для тестирования
type mockNotificationRepository struct {
	store map[uuid.UUID]*model.Notification
}

// NextID - генерирует следующий уникальный идентификатор
func (m *mockNotificationRepository) NextID() (uuid.UUID, error) {
	return uuid.NewV7()
}

// Store - сохраняет уведомление в хранилище
func (m *mockNotificationRepository) Store(notification *model.Notification) error {
	m.store[notification.ID] = notification
	return nil
}

// Find - находит уведомление по идентификатору
func (m *mockNotificationRepository) Find(id uuid.UUID) (*model.Notification, error) {
	if notification, ok := m.store[id]; ok {
		return notification, nil
	}
	return nil, model.ErrNotificationNotFound
}

// List - получает список уведомлений с пагинацией и фильтрацией
func (m *mockNotificationRepository) List(page, limit int, recipient *string) ([]*model.Notification, int, error) {
	var notifications []*model.Notification
	for _, notification := range m.store {
		// Если задан фильтр по получателю, проверяем его
		if recipient != nil && notification.Recipient != *recipient {
			continue
		}
		notifications = append(notifications, notification)
	}
	
	// Простая пагинация для тестов
	start := (page - 1) * limit
	end := start + limit
	if start > len(notifications) {
		return []*model.Notification{}, len(notifications), nil
	}
	if end > len(notifications) {
		end = len(notifications)
	}
	
	return notifications[start:end], len(notifications), nil
}

// UpdateStatus - обновляет статус уведомления
func (m *mockNotificationRepository) UpdateStatus(id uuid.UUID, status model.NotificationStatus, sentAt *time.Time) error {
	if notification, ok := m.store[id]; ok {
		notification.Status = status
		notification.SentAt = sentAt
		return nil
	}
	return model.ErrNotificationNotFound
}