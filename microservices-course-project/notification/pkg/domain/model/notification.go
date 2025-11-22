package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Определение ошибок, которые могут возникнуть при работе с уведомлениями
var (
	ErrNotificationNotFound = errors.New("notification not found")  // Уведомление не найдено
	ErrInvalidRecipient     = errors.New("invalid recipient")      // Недопустимый получатель
	ErrInvalidContent       = errors.New("invalid content")        // Недопустимое содержание
	ErrInvalidType          = errors.New("invalid notification type") // Недопустимый тип уведомления
)

// NotificationStatus - тип для статуса уведомления
type NotificationStatus string

// Константы для различных статусов уведомления
const (
	Pending   NotificationStatus = "pending"   // В ожидании отправки
	Sent      NotificationStatus = "sent"      // Отправлено
	Failed    NotificationStatus = "failed"    // Ошибка отправки
	Cancelled NotificationStatus = "cancelled" // Отменено
)

// NotificationType - тип для типа уведомления
type NotificationType string

// Константы для различных типов уведомлений
const (
	Email NotificationType = "email" // Email уведомление
	SMS   NotificationType = "sms"   // SMS уведомление
	Push  NotificationType = "push"  // Push уведомление
)

// Notification - основная сущность уведомления
type Notification struct {
	ID        uuid.UUID          // Уникальный идентификатор уведомления
	Recipient string             // Получатель уведомления
	Subject   string             // Тема уведомления
	Content   string             // Содержание уведомления
	Type      NotificationType   // Тип уведомления
	Status    NotificationStatus // Статус уведомления
	CreatedAt time.Time          // Время создания уведомления
	SentAt    *time.Time         // Время отправки уведомления (если отправлено)
}

// NotificationRepository - интерфейс для работы с репозиторием уведомлений
// Этот интерфейс определяет контракт для всех реализаций репозитория уведомлений
type NotificationRepository interface {
	// NextID - генерирует следующий уникальный идентификатор
	NextID() (uuid.UUID, error)
	
	// Store - сохраняет уведомление в хранилище
	Store(notification *Notification) error
	
	// Find - находит уведомление по идентификатору
	Find(id uuid.UUID) (*Notification, error)
	
	// List - получает список уведомлений с пагинацией и фильтрацией
	List(page, limit int, recipient *string) ([]*Notification, int, error)
	
	// UpdateStatus - обновляет статус уведомления
	UpdateStatus(id uuid.UUID, status NotificationStatus, sentAt *time.Time) error
}