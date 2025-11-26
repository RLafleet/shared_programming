package client

import (
	"context"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	api "notification/api/server/notificationinternal"
)

type NotificationClient interface {
	Ping(ctx context.Context) (string, error)
}

type notificationClient struct {
	client api.NotificationInternalServiceClient
}

func NewNotificationClient(address string) (NotificationClient, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Wrap(err, "failed to create gRPC client connection")
	}

	client := api.NewNotificationInternalServiceClient(conn)
	return &notificationClient{client: client}, nil
}

func (c *notificationClient) Ping(ctx context.Context) (string, error) {
	resp, err := c.client.Ping(ctx, &api.PingRequest{})
	if err != nil {
		return "", errors.Wrap(err, "failed to ping notification service")
	}

	return resp.Message, nil
}