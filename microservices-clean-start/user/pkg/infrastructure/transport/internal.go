package transport

import (
	"context"

	api "user/api/server/userinternal"
)

func NewInternalAPI() api.UserInternalServiceServer {
	return &internalAPI{}
}

type internalAPI struct {
	api.UnimplementedUserInternalServiceServer
}

func (i *internalAPI) Ping(_ context.Context, _ *api.PingRequest) (*api.PingResponse, error) {
	return &api.PingResponse{
		Message: "pong",
	}, nil
}
