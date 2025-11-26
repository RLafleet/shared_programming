package client

import (
	"context"

	"github.com/pkg/errors"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/protobuf/types/known/emptypb"

	api "user/api/server/userinternal"
)

type UserClient interface {
	Ping(ctx context.Context) (string, error)
}

type userClient struct {
	client api.UserInternalServiceClient
}

func NewUserClient(address string) (UserClient, error) {
	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, errors.Wrap(err, "failed to create gRPC client connection")
	}

	client := api.NewUserInternalServiceClient(conn)
	return &userClient{client: client}, nil
}

func (c *userClient) Ping(ctx context.Context) (string, error) {
	resp, err := c.client.Ping(ctx, &api.PingRequest{})
	if err != nil {
		return "", errors.Wrap(err, "failed to ping user service")
	}

	return resp.Message, nil
}

func toProtoUser(user *application.User) *api.User {
	if user == nil {
		return nil
	}

	return &api.User{
		Id:        user.ID.String(),
		Login:     user.Login,
		Email:     user.Email,
		CreatedAt: user.CreatedAt.String(),
		UpdatedAt: user.UpdatedAt.String(),
	}
}