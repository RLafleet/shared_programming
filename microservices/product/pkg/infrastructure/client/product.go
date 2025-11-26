package client

import (
	"context"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	api "product/api/server/productinternal"
)

type ProductClient interface {
	Ping(ctx context.Context) (string, error)
}

type productClient struct {
	client api.ProductInternalServiceClient
}

func NewProductClient(address string) (ProductClient, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Wrap(err, "failed to create gRPC client connection")
	}

	client := api.NewProductInternalServiceClient(conn)
	return &productClient{client: client}, nil
}

func (c *productClient) Ping(ctx context.Context) (string, error) {
	resp, err := c.client.Ping(ctx, &api.PingRequest{})
	if err != nil {
		return "", errors.Wrap(err, "failed to ping product service")
	}

	return resp.Message, nil
}