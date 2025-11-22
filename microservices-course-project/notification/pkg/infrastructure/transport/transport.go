package transport

import (
	"context"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	api "notification/pkg/infrastructure/transport/notificationinternal"
	"notification/pkg/domain/model"
	"notification/pkg/domain/service"
)

// notificationAPI - реализация gRPC API для работы с уведомлениями
type notificationAPI struct {
	api.UnimplementedNotificationInternalServiceServer
	notificationService service.Notification
}

// NewNotificationAPI - создает новый экземпляр gRPC API для уведомлений
func NewNotificationAPI(notificationService service.Notification) api.NotificationInternalServiceServer {
	return &notificationAPI{
		notificationService: notificationService,
	}
}

// Ping - простой метод для проверки работоспособности сервиса
func (n *notificationAPI) Ping(ctx context.Context, req *api.PingRequest) (*api.PingResponse, error) {
	return &api.PingResponse{
		Message: "pong",
	}, nil
}

// SendNotification - отправляет уведомление
func (n *notificationAPI) SendNotification(ctx context.Context, req *api.SendNotificationRequest) (*api.SendNotificationResponse, error) {
	// Проверяем входные параметры
	if req.Recipient == "" {
		return nil, status.Error(codes.InvalidArgument, "recipient is required")
	}
	
	if req.Content == "" {
		return nil, status.Error(codes.InvalidArgument, "content is required")
	}
	
	if req.Type == "" {
		return nil, status.Error(codes.InvalidArgument, "type is required")
	}

	// Преобразуем строковый тип уведомления в тип модели
	notificationType := model.NotificationType(req.Type)
	
	// Проверяем допустимые типы уведомлений
	switch notificationType {
	case model.Email, model.SMS, model.Push:
		// Допустимые типы
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid notification type")
	}

	// Отправляем уведомление через сервис
	notification, err := n.notificationService.SendNotification(req.Recipient, req.Subject, req.Content, notificationType)
	if err != nil {
		if errors.Is(err, model.ErrInvalidRecipient) {
			return nil, status.Error(codes.InvalidArgument, "invalid recipient")
		}
		if errors.Is(err, model.ErrInvalidContent) {
			return nil, status.Error(codes.InvalidArgument, "invalid content")
		}
		if errors.Is(err, model.ErrInvalidType) {
			return nil, status.Error(codes.InvalidArgument, "invalid notification type")
		}
		return nil, status.Error(codes.Internal, "failed to send notification")
	}

	// Возвращаем ответ
	return &api.SendNotificationResponse{
		NotificationId: notification.ID.String(),
		Status:         string(notification.Status),
	}, nil
}

// GetNotification - получает информацию об уведомлении
func (n *notificationAPI) GetNotification(ctx context.Context, req *api.GetNotificationRequest) (*api.GetNotificationResponse, error) {
	// Проверяем входные параметры
	if req.NotificationId == "" {
		return nil, status.Error(codes.InvalidArgument, "notification_id is required")
	}

	// Преобразуем строковый идентификатор уведомления в UUID
	notificationID, err := uuid.Parse(req.NotificationId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid notification_id format")
	}

	// Получаем уведомление через сервис
	notification, err := n.notificationService.GetNotification(notificationID)
	if err != nil {
		if errors.Is(err, model.ErrNotificationNotFound) {
			return nil, status.Error(codes.NotFound, "notification not found")
		}
		return nil, status.Error(codes.Internal, "failed to get notification")
	}

	// Преобразуем время в строки
	createdAt := notification.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
	var sentAt string
	if notification.SentAt != nil {
		sentAt = notification.SentAt.Format("2006-01-02T15:04:05Z07:00")
	}

	// Возвращаем ответ
	return &api.GetNotificationResponse{
		NotificationId: notification.ID.String(),
		Recipient:      notification.Recipient,
		Subject:        notification.Subject,
		Content:        notification.Content,
		Type:           string(notification.Type),
		Status:         string(notification.Status),
		CreatedAt:      createdAt,
		SentAt:         sentAt,
	}, nil
}

// ListNotifications - получает список уведомлений
func (n *notificationAPI) ListNotifications(ctx context.Context, req *api.ListNotificationsRequest) (*api.ListNotificationsResponse, error) {
	// Устанавливаем значения по умолчанию для пагинации
	page := int(req.Page)
	if page < 1 {
		page = 1
	}
	
	limit := int(req.Limit)
	if limit < 1 {
		limit = 10
	}
	if limit > 100 {
		limit = 100
	}

	// Подготавливаем фильтр по получателю
	var recipient *string
	if req.Recipient != "" {
		recipient = &req.Recipient
	}

	// Получаем список уведомлений через сервис
	notifications, total, err := n.notificationService.ListNotifications(page, limit, recipient)
	if err != nil {
		return nil, status.Error(codes.Internal, "failed to list notifications")
	}

	// Преобразуем доменные модели в gRPC сообщения
	apiNotifications := make([]*api.Notification, len(notifications))
	for i, notification := range notifications {
		// Преобразуем время в строки
		createdAt := notification.CreatedAt.Format("2006-01-02T15:04:05Z07:00")
		var sentAt string
		if notification.SentAt != nil {
			sentAt = notification.SentAt.Format("2006-01-02T15:04:05Z07:00")
		}

		apiNotifications[i] = &api.Notification{
			NotificationId: notification.ID.String(),
			Recipient:      notification.Recipient,
			Subject:        notification.Subject,
			Content:        notification.Content,
			Type:           string(notification.Type),
			Status:         string(notification.Status),
			CreatedAt:      createdAt,
			SentAt:         sentAt,
		}
	}

	// Возвращаем ответ
	return &api.ListNotificationsResponse{
		Notifications: apiNotifications,
		Total:         int32(total),
		Page:          int32(page),
		Limit:         int32(limit),
	}, nil
}

// MakeLoggerServerInterceptor - создает интерцептор для логгирования запросов
func MakeLoggerServerInterceptor(logger *log.Logger) func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// Логируем начало обработки запроса
		logger.WithField("method", info.FullMethod).Info("gRPC request started")

		// Обрабатываем запрос
		resp, err := handler(ctx, req)

		// Логируем завершение обработки запроса
		if err != nil {
			logger.WithField("method", info.FullMethod).WithError(err).Error("gRPC request failed")
		} else {
			logger.WithField("method", info.FullMethod).Info("gRPC request completed")
		}

		return resp, err
	}
}

// ErrorInterceptor - интерцептор для обработки ошибок
type ErrorInterceptor struct {
	Logger *log.Logger
}

// TranslateGRPCError - преобразует ошибки в gRPC формат
func (e ErrorInterceptor) TranslateGRPCError(err error) error {
	if err == nil {
		return nil
	}

	// Если ошибка уже в gRPC формате, возвращаем как есть
	if _, ok := status.FromError(err); ok {
		return err
	}

	// Логируем внутреннюю ошибку
	e.Logger.WithError(err).Error("Internal error occurred")

	// Возвращаем общую ошибку сервера
	return status.Error(codes.Internal, "internal server error")
}