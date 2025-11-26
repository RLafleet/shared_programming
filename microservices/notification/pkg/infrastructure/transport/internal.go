package transport

import (
	"context"

	"github.com/google/uuid"

	api "notification/api/server/notificationinternal"
	"notification/pkg/application"
	"notification/pkg/domain/model"
)

func NewInternalAPI(appService application.NotificationService) api.NotificationInternalServiceServer {
	return &internalAPI{
		appService: appService,
	}
}

type internalAPI struct {
	appService application.NotificationService
}

func (i *internalAPI) Ping(_ context.Context, _ *api.PingRequest) (*api.PingResponse, error) {
	return &api.PingResponse{
		Message: "pong",
	}, nil
}

func (i *internalAPI) RegisterRecipient(ctx context.Context, req *api.RegisterRecipientRequest) (*api.RegisterRecipientResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}
	
	err = i.appService.RegisterRecipient(ctx, userID, req.Email, req.Tg)
	if err != nil {
		return nil, err
	}

	return &api.RegisterRecipientResponse{}, nil
}

func (i *internalAPI) ScheduleNotification(ctx context.Context, req *api.ScheduleNotificationRequest) (*api.ScheduleNotificationResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}
	
	// Convert channel string to enum
	var channel model.NotificationChannel
	switch req.Channel {
	case "email":
		channel = model.Email
	case "telegram":
		channel = model.Telegram
	default:
		// Default to email if unknown channel
		channel = model.Email
	}
	
	notificationID, err := i.appService.ScheduleNotification(ctx, userID, channel, req.Message)
	if err != nil {
		return nil, err
	}

	return &api.ScheduleNotificationResponse{
		NotificationId: notificationID.String(),
	}, nil
}

func (i *internalAPI) SendNotification(ctx context.Context, req *api.SendNotificationRequest) (*api.SendNotificationResponse, error) {
	notificationID, err := uuid.Parse(req.NotificationId)
	if err != nil {
		return nil, err
	}
	
	err = i.appService.SendNotification(ctx, notificationID)
	if err != nil {
		return nil, err
	}

	return &api.SendNotificationResponse{}, nil
}

func (i *internalAPI) MarkNotificationAsFailed(ctx context.Context, req *api.MarkNotificationAsFailedRequest) (*api.MarkNotificationAsFailedResponse, error) {
	notificationID, err := uuid.Parse(req.NotificationId)
	if err != nil {
		return nil, err
	}
	
	err = i.appService.MarkAsFailed(ctx, notificationID, req.Reason)
	if err != nil {
		return nil, err
	}

	return &api.MarkNotificationAsFailedResponse{}, nil
}