package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/pkg/errors"

	"notification/pkg/domain/model"
)

// Repository for notifications with context support
type notificationRepository struct {
	db *sqlx.DB
}

func NewNotificationRepository(db *sqlx.DB) model.NotificationRepository {
	return &notificationRepository{db: db}
}

func (r *notificationRepository) NextID(ctx context.Context) (uuid.UUID, error) {
	return uuid.NewV7()
}

func (r *notificationRepository) StoreNotification(ctx context.Context, notification *model.Notification) error {
	query := `
		INSERT INTO notifications (id, recipient_id, channel, message, status, failure_reason, created_at, updated_at, sent_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			recipient_id = VALUES(recipient_id),
			channel = VALUES(channel),
			message = VALUES(message),
			status = VALUES(status),
			failure_reason = VALUES(failure_reason),
			updated_at = VALUES(updated_at),
			sent_at = VALUES(sent_at)
	`

	_, err := r.db.ExecContext(ctx, query,
		notification.ID,
		notification.RecipientID,
		int(notification.Channel),
		notification.Message,
		int(notification.Status),
		notification.FailureReason,
		notification.CreatedAt,
		notification.UpdatedAt,
		notification.SentAt,
	)

	return errors.Wrap(err, "failed to store notification")
}

func (r *notificationRepository) FindNotification(ctx context.Context, id uuid.UUID) (*model.Notification, error) {
	query := `
		SELECT id, recipient_id, channel, message, status, failure_reason, created_at, updated_at, sent_at
		FROM notifications
		WHERE id = ?
	`

	var notification struct {
		ID            string         `db:"id"`
		RecipientID   string         `db:"recipient_id"`
		Channel       int            `db:"channel"`
		Message       string         `db:"message"`
		Status        int            `db:"status"`
		FailureReason sql.NullString `db:"failure_reason"`
		CreatedAt     time.Time      `db:"created_at"`
		UpdatedAt     time.Time      `db:"updated_at"`
		SentAt        sql.NullTime   `db:"sent_at"`
	}

	err := r.db.GetContext(ctx, &notification, query, id.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrNotificationNotFound
		}
		return nil, errors.Wrap(err, "failed to find notification by id")
	}

	notificationID, err := uuid.Parse(notification.ID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse notification id")
	}

	recipientID, err := uuid.Parse(notification.RecipientID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse recipient id")
	}

	return &model.Notification{
		ID:            notificationID,
		RecipientID:   recipientID,
		Channel:       model.NotificationChannel(notification.Channel),
		Message:       notification.Message,
		Status:        model.NotificationStatus(notification.Status),
		FailureReason: nullStringToPtr(notification.FailureReason),
		CreatedAt:     notification.CreatedAt,
		UpdatedAt:     notification.UpdatedAt,
		SentAt:        nullTimeToPtr(notification.SentAt),
	}, nil
}

func (r *notificationRepository) StoreRecipient(ctx context.Context, recipient *model.Recipient) error {
	query := `
		INSERT INTO recipients (user_id, email, tg, updated_at)
		VALUES (?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			email = VALUES(email),
			tg = VALUES(tg),
			updated_at = VALUES(updated_at)
	`

	_, err := r.db.ExecContext(ctx, query,
		recipient.UserID,
		recipient.Email,
		recipient.Tg,
		recipient.UpdatedAt,
	)

	return errors.Wrap(err, "failed to store recipient")
}

func (r *notificationRepository) FindRecipientByUserID(ctx context.Context, userID uuid.UUID) (*model.Recipient, error) {
	query := `
		SELECT user_id, email, tg, updated_at
		FROM recipients
		WHERE user_id = ?
	`

	var recipient struct {
		UserID    string         `db:"user_id"`
		Email     sql.NullString `db:"email"`
		Tg        sql.NullString `db:"tg"`
		UpdatedAt time.Time      `db:"updated_at"`
	}

	err := r.db.GetContext(ctx, &recipient, query, userID.String())
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, model.ErrRecipientNotFound
		}
		return nil, errors.Wrap(err, "failed to find recipient by user id")
	}

	userIDParsed, err := uuid.Parse(recipient.UserID)
	if err != nil {
		return nil, errors.Wrap(err, "failed to parse user id")
	}

	return &model.Recipient{
		UserID:    userIDParsed,
		Email:     nullStringToPtr(recipient.Email),
		Tg:        nullStringToPtr(recipient.Tg),
		UpdatedAt: recipient.UpdatedAt,
	}, nil
}

func nullStringToPtr(ns sql.NullString) *string {
	if ns.Valid {
		return &ns.String
	}
	return nil
}

func nullTimeToPtr(nt sql.NullTime) *time.Time {
	if nt.Valid {
		return &nt.Time
	}
	return nil
}