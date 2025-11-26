package client

import (
	"context"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	api "payment/api/server/paymentinternal"
)

type PaymentClient interface {
	Ping(ctx context.Context) (string, error)
}

type paymentClient struct {
	client api.PaymentInternalServiceClient
}

func NewPaymentClient(address string) (PaymentClient, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Wrap(err, "failed to create gRPC client connection")
	}

	client := api.NewPaymentInternalServiceClient(conn)
	return &paymentClient{client: client}, nil
}

func (c *paymentClient) Ping(ctx context.Context) (string, error) {
	resp, err := c.client.Ping(ctx, &api.PingRequest{})
	if err != nil {
		return "", errors.Wrap(err, "failed to ping payment service")
	}

	return resp.Message, nil
}