package model

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotificationNotFound = errors.New("notification not found")
	ErrRecipientNotFound    = errors.New("recipient not found")
	ErrUnsupportedChannel   = errors.New("recipient does not support this channel")
)

type NotificationStatus int

const (
	Pending NotificationStatus = iota
	Completed
	Failed
)

type NotificationChannel int

const (
	Email NotificationChannel = iota
	Telegram
)

type Notification struct {
	ID            uuid.UUID
	RecipientID   uuid.UUID 
	Channel       NotificationChannel
	Message       string
	Status        NotificationStatus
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

type NotificationRepository interface {
	NextID(ctx context.Context) (uuid.UUID, error)
	StoreNotification(ctx context.Context, notification *Notification) error
	FindNotification(ctx context.Context, id uuid.UUID) (*Notification, error)
	StoreRecipient(ctx context.Context, recipient *Recipient) error
	FindRecipientByUserID(ctx context.Context, userID uuid.UUID) (*Recipient, error)
}