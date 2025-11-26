package transport

import (
	"context"

	"github.com/google/uuid"

	api "user/api/server/userinternal"
	"user/pkg/application"
)

func NewInternalAPI(appService application.UserService) api.UserInternalServiceServer {
	return &internalAPI{
		appService: appService,
	}
}

type internalAPI struct {
	appService application.UserService
}

func (i *internalAPI) Ping(_ context.Context, _ *api.PingRequest) (*api.PingResponse, error) {
	return &api.PingResponse{
		Message: "pong",
	}, nil
}

func (i *internalAPI) CreateUser(ctx context.Context, req *api.CreateUserRequest) (*api.CreateUserResponse, error) {
	userID, err := i.appService.CreateUser(ctx, req.Login, req.Email, req.Tg)
	if err != nil {
		return nil, err
	}

	return &api.CreateUserResponse{
		UserId: userID.String(),
	}, nil
}

func (i *internalAPI) UpdateUser(ctx context.Context, req *api.UpdateUserRequest) (*api.UpdateUserResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}
	
	err = i.appService.UpdateUser(ctx, userID, req.Login, req.Email, req.Tg)
	if err != nil {
		return nil, err
	}

	return &api.UpdateUserResponse{}, nil
}

func (i *internalAPI) DeleteUser(ctx context.Context, req *api.DeleteUserRequest) (*api.DeleteUserResponse, error) {
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, err
	}
	
	err = i.appService.DeleteUser(ctx, userID)
	if err != nil {
		return nil, err
	}

	return &api.DeleteUserResponse{}, nil
}