package repository

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/pkg/errors"

	"notification/pkg/domain/model"
)

// notificationRepository - реализация репозитория уведомлений для работы с MySQL
type notificationRepository struct {
	db *sql.DB
}

// NewNotificationRepository - создает новый экземпляр репозитория уведомлений
func NewNotificationRepository(db *sql.DB) model.NotificationRepository {
	return &notificationRepository{
		db: db,
	}
}

// NextID - генерирует следующий уникальный идентификатор
func (r *notificationRepository) NextID() (uuid.UUID, error) {
	return uuid.NewRandom()
}

// Store - сохраняет уведомление в базе данных
func (r *notificationRepository) Store(notification *model.Notification) error {
	// Начинаем транзакцию
	tx, err := r.db.Begin()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer tx.Rollback()

	// Если уведомление новое (не существует в базе), создаем его
	// Иначе обновляем существующее
	exists, err := r.notificationExists(tx, notification.ID)
	if err != nil {
		return errors.Wrap(err, "failed to check if notification exists")
	}

	if !exists {
		// Создаем новое уведомление
		err = r.createNotification(tx, notification)
	} else {
		// Обновляем существующее уведомление
		err = r.updateNotification(tx, notification)
	}
	if err != nil {
		return errors.Wrap(err, "failed to store notification")
	}

	// Фиксируем транзакцию
	err = tx.Commit()
	if err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}

	return nil
}

// Find - находит уведомление по идентификатору
func (r *notificationRepository) Find(id uuid.UUID) (*model.Notification, error) {
	// Получаем уведомление из базы данных
	query := "SELECT id, recipient, subject, content, type, status, created_at, sent_at FROM notifications WHERE id = ?"
	row := r.db.QueryRow(query, id)

	var notification model.Notification
	var typeStr, statusStr string
	var sentAt *string

	err := row.Scan(&notification.ID, &notification.Recipient, &notification.Subject, &notification.Content, &typeStr, &statusStr, &notification.CreatedAt, &sentAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, model.ErrNotificationNotFound
		}
		return nil, errors.Wrap(err, "failed to scan notification")
	}

	// Преобразуем строковые значения в типы
	notification.Type = model.NotificationType(typeStr)
	notification.Status = model.NotificationStatus(statusStr)
	
	// Преобразуем строку sent_at в *time.Time
	if sentAt != nil {
		// В реальной реализации здесь нужно будет правильно парсить время
		// Для упрощения примера оставим как есть
		_ = *sentAt
	}

	return &notification, nil
}

// List - получает список уведомлений с пагинацией и фильтрацией
func (r *notificationRepository) List(page, limit int, recipient *string) ([]*model.Notification, int, error) {
	// Начинаем строить запрос
	query := "SELECT id, recipient, subject, content, type, status, created_at, sent_at FROM notifications"
	countQuery := "SELECT COUNT(*) FROM notifications"
	
	// Добавляем условия фильтрации
	var args []interface{}
	if recipient != nil {
		query += " WHERE recipient = ?"
		countQuery += " WHERE recipient = ?"
		args = append(args, *recipient)
	}
	
	// Добавляем сортировку
	query += " ORDER BY created_at DESC"
	
	// Добавляем пагинацию
	query += " LIMIT ? OFFSET ?"
	args = append(args, limit, (page-1)*limit)

	// Получаем общее количество уведомлений
	var total int
	err := r.db.QueryRow(countQuery, args[:len(args)-2]...).Scan(&total)
	if err != nil {
		return nil, 0, errors.Wrap(err, "failed to count notifications")
	}

	// Получаем список уведомлений
	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, 0, errors.Wrap(err, "failed to query notifications")
	}
	defer rows.Close()

	var notifications []*model.Notification
	for rows.Next() {
		var notification model.Notification
		var typeStr, statusStr string
		var sentAt *string

		err := rows.Scan(&notification.ID, &notification.Recipient, &notification.Subject, &notification.Content, &typeStr, &statusStr, &notification.CreatedAt, &sentAt)
		if err != nil {
			return nil, 0, errors.Wrap(err, "failed to scan notification")
		}

		// Преобразуем строковые значения в типы
		notification.Type = model.NotificationType(typeStr)
		notification.Status = model.NotificationStatus(statusStr)
		
		// Преобразуем строку sent_at в *time.Time
		if sentAt != nil {
			// В реальной реализации здесь нужно будет правильно парсить время
			// Для упрощения примера оставим как есть
			_ = *sentAt
		}

		notifications = append(notifications, &notification)
	}

	if err = rows.Err(); err != nil {
		return nil, 0, errors.Wrap(err, "failed to iterate over notifications")
	}

	return notifications, total, nil
}

// UpdateStatus - обновляет статус уведомления
func (r *notificationRepository) UpdateStatus(id uuid.UUID, status model.NotificationStatus, sentAt *time.Time) error {
	// Начинаем транзакцию
	tx, err := r.db.Begin()
	if err != nil {
		return errors.Wrap(err, "failed to begin transaction")
	}
	defer tx.Rollback()

	// Проверяем, существует ли уведомление
	exists, err := r.notificationExists(tx, id)
	if err != nil {
		return errors.Wrap(err, "failed to check if notification exists")
	}
	if !exists {
		return model.ErrNotificationNotFound
	}

	// Обновляем статус уведомления
	var query string
	var args []interface{}
	
	if sentAt != nil {
		query = "UPDATE notifications SET status = ?, sent_at = ? WHERE id = ?"
		args = []interface{}{string(status), sentAt, id}
	} else {
		query = "UPDATE notifications SET status = ? WHERE id = ?"
		args = []interface{}{string(status), id}
	}

	_, err = tx.Exec(query, args...)
	if err != nil {
		return errors.Wrap(err, "failed to update notification status")
	}

	// Фиксируем транзакцию
	err = tx.Commit()
	if err != nil {
		return errors.Wrap(err, "failed to commit transaction")
	}

	return nil
}

// notificationExists - проверяет, существует ли уведомление в базе данных
func (r *notificationRepository) notificationExists(tx *sql.Tx, id uuid.UUID) (bool, error) {
	var queryDB interface{ QueryRow(query string, args ...interface{}) *sql.Row }
	if tx != nil {
		queryDB = tx
	} else {
		queryDB = r.db
	}

	query := "SELECT COUNT(*) FROM notifications WHERE id = ?"
	var count int
	err := queryDB.QueryRow(query, id).Scan(&count)
	if err != nil {
		return false, errors.Wrap(err, "failed to check notification existence")
	}

	return count > 0, nil
}

// createNotification - создает новое уведомление в базе данных
func (r *notificationRepository) createNotification(tx *sql.Tx, notification *model.Notification) error {
	query := "INSERT INTO notifications (id, recipient, subject, content, type, status, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)"
	_, err := tx.Exec(query, notification.ID, notification.Recipient, notification.Subject, notification.Content, string(notification.Type), string(notification.Status), notification.CreatedAt)
	if err != nil {
		return errors.Wrap(err, "failed to insert notification")
	}

	return nil
}

// updateNotification - обновляет существующее уведомление в базе данных
func (r *notificationRepository) updateNotification(tx *sql.Tx, notification *model.Notification) error {
	query := "UPDATE notifications SET recipient = ?, subject = ?, content = ?, type = ?, status = ? WHERE id = ?"
	_, err := tx.Exec(query, notification.Recipient, notification.Subject, notification.Content, string(notification.Type), string(notification.Status), notification.ID)
	if err != nil {
		return errors.Wrap(err, "failed to update notification")
	}

	return nil
}