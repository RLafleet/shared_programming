package client

import (
	"context"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	api "order/api/server/orderinternal"
)

type OrderClient interface {
	Ping(ctx context.Context) (string, error)
}

type orderClient struct {
	client api.OrderInternalServiceClient
}

func NewOrderClient(address string) (OrderClient, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Wrap(err, "failed to create gRPC client connection")
	}

	client := api.NewOrderInternalServiceClient(conn)
	return &orderClient{client: client}, nil
}

func (c *orderClient) Ping(ctx context.Context) (string, error) {
	resp, err := c.client.Ping(ctx, &api.PingRequest{})
	if err != nil {
		return "", errors.Wrap(err, "failed to ping order service")
	}

	return resp.Message, nil
}