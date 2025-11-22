package service

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"notification/pkg/domain/model"
)

// Определение ошибок, специфичных для сервиса уведомлений
var (
	ErrNotificationAlreadySent = errors.New("notification already sent") // Уведомление уже отправлено
)

// Notification - интерфейс сервиса уведомлений
type Notification interface {
	// SendNotification - отправляет уведомление
	SendNotification(recipient, subject, content string, notificationType model.NotificationType) (*model.Notification, error)
	
	// GetNotification - получает информацию об уведомлении
	GetNotification(notificationID uuid.UUID) (*model.Notification, error)
	
	// ListNotifications - получает список уведомлений с пагинацией и фильтрацией
	ListNotifications(page, limit int, recipient *string) ([]*model.Notification, int, error)
	
	// UpdateNotificationStatus - обновляет статус уведомления
	UpdateNotificationStatus(notificationID uuid.UUID, status model.NotificationStatus) error
}

// notificationService - реализация сервиса уведомлений
type notificationService struct {
	repo model.NotificationRepository
}

// NewNotificationService - создает новый экземпляр сервиса уведомлений
func NewNotificationService(repo model.NotificationRepository) Notification {
	return &notificationService{
		repo: repo,
	}
}

// SendNotification - отправляет уведомление
func (n *notificationService) SendNotification(recipient, subject, content string, notificationType model.NotificationType) (*model.Notification, error) {
	// Валидация входных данных
	if recipient == "" {
		return nil, model.ErrInvalidRecipient
	}
	
	if content == "" {
		return nil, model.ErrInvalidContent
	}
	
	// Проверяем тип уведомления
	switch notificationType {
	case model.Email, model.SMS, model.Push:
		// Допустимые типы
	default:
		return nil, model.ErrInvalidType
	}

	// Генерируем новый уникальный идентификатор для уведомления
	notificationID, err := n.repo.NextID()
	if err != nil {
		return nil, err
	}

	// Создаем новое уведомление
	currentTime := time.Now()
	notification := &model.Notification{
		ID:        notificationID,
		Recipient: recipient,
		Subject:   subject,
		Content:   content,
		Type:      notificationType,
		Status:    model.Pending, // Новое уведомление имеет статус "в ожидании"
		CreatedAt: currentTime,
	}

	// Сохраняем уведомление в репозитории
	err = n.repo.Store(notification)
	if err != nil {
		return nil, err
	}

	// Здесь можно добавить логику отправки уведомления через внешние сервисы
	// Например, отправка email через SMTP, SMS через SMS-шлюз и т.д.
	// Для упрощения примера мы просто сохраняем уведомление в базе данных

	return notification, nil
}

// GetNotification - получает информацию об уведомлении
func (n *notificationService) GetNotification(notificationID uuid.UUID) (*model.Notification, error) {
	// Ищем уведомление в репозитории
	notification, err := n.repo.Find(notificationID)
	if err != nil {
		return nil, err
	}

	return notification, nil
}

// ListNotifications - получает список уведомлений с пагинацией и фильтрацией
func (n *notificationService) ListNotifications(page, limit int, recipient *string) ([]*model.Notification, int, error) {
	// Проверяем параметры пагинации
	if page < 1 {
		page = 1
	}
	
	if limit < 1 || limit > 100 {
		limit = 10
	}

	// Получаем список уведомлений из репозитория
	notifications, total, err := n.repo.List(page, limit, recipient)
	if err != nil {
		return nil, 0, err
	}

	return notifications, total, nil
}

// UpdateNotificationStatus - обновляет статус уведомления
func (n *notificationService) UpdateNotificationStatus(notificationID uuid.UUID, status model.NotificationStatus) error {
	// Получаем уведомление из репозитория
	notification, err := n.repo.Find(notificationID)
	if err != nil {
		return err
	}

	// Проверяем, можно ли изменить статус
	if notification.Status == model.Sent && status != model.Sent {
		return ErrNotificationAlreadySent
	}

	// Определяем время отправки, если статус меняется на "отправлено"
	var sentAt *time.Time
	if status == model.Sent && notification.Status != model.Sent {
		now := time.Now()
		sentAt = &now
	}

	// Обновляем статус уведомления через репозиторий
	err = n.repo.UpdateStatus(notificationID, status, sentAt)
	if err != nil {
		return err
	}

	return nil
}