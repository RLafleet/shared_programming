package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"notification/pkg/domain/model"
	"notification/pkg/domain/service"
)

// NotificationService is the application service interface for notifications
type NotificationService interface {
	RegisterRecipient(ctx context.Context, userID uuid.UUID, email, tg *string) error
	ScheduleNotification(ctx context.Context, userID uuid.UUID, channel model.NotificationChannel, message string) (uuid.UUID, error)
	SendNotification(ctx context.Context, notificationID uuid.UUID) error
	MarkAsFailed(ctx context.Context, notificationID uuid.UUID, reason string) error
}

type notificationService struct {
	domainService service.Notification
}

func NewNotificationService(domainService service.Notification) NotificationService {
	return &notificationService{
		domainService: domainService,
	}
}

func (s *notificationService) RegisterRecipient(ctx context.Context, userID uuid.UUID, email, tg *string) error {
	return s.domainService.RegisterRecipient(ctx, userID, email, tg)
}

func (s *notificationService) ScheduleNotification(ctx context.Context, userID uuid.UUID, channel model.NotificationChannel, message string) (uuid.UUID, error) {
	return s.domainService.ScheduleNotification(ctx, userID, channel, message)
}

func (s *notificationService) SendNotification(ctx context.Context, notificationID uuid.UUID) error {
	return s.domainService.SendNotification(ctx, notificationID)
}

func (s *notificationService) MarkAsFailed(ctx context.Context, notificationID uuid.UUID, reason string) error {
	return s.domainService.MarkAsFailed(ctx, notificationID, reason)
}

func fromDomainNotification(domainNotification *model.Notification) *Notification {
	if domainNotification == nil {
		return nil
	}
	
	return &Notification{
		ID:            domainNotification.ID,
		RecipientID:   domainNotification.RecipientID,
		Channel:       domainNotification.Channel,
		Message:       domainNotification.Message,
		Status:        domainNotification.Status,
		FailureReason: domainNotification.FailureReason,
		CreatedAt:     domainNotification.CreatedAt,
		UpdatedAt:     domainNotification.UpdatedAt,
		SentAt:        domainNotification.SentAt,
	}
}

func fromDomainRecipient(domainRecipient *model.Recipient) *Recipient {
	if domainRecipient == nil {
		return nil
	}
	
	return &Recipient{
		UserID:    domainRecipient.UserID,
		Email:     domainRecipient.Email,
		Tg:        domainRecipient.Tg,
		UpdatedAt: domainRecipient.UpdatedAt,
	}
}

type Notification struct {
	ID            uuid.UUID
	RecipientID   uuid.UUID
	Channel       model.NotificationChannel
	Message       string
	Status        model.NotificationStatus
	FailureReason *string
	CreatedAt     time.Time
	UpdatedAt     time.Time
	SentAt        *time.Time
}

type Recipient struct {
	UserID    uuid.UUID
	Email     *string
	Tg        *string
	UpdatedAt time.Time
}