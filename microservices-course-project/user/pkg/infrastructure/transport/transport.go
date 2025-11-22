package transport

import (
	"context"

	"github.com/google/uuid"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	api "user/pkg/infrastructure/transport/userinternal"
	"user/pkg/domain/model"
	"user/pkg/domain/service"
)

// userAPI - реализация gRPC API для работы с пользователями
type userAPI struct {
	api.UnimplementedUserInternalServiceServer
	userService service.User
}

// NewUserAPI - создает новый экземпляр gRPC API для пользователей
func NewUserAPI(userService service.User) api.UserInternalServiceServer {
	return &userAPI{
		userService: userService,
	}
}

// Ping - простой метод для проверки работоспособности сервиса
func (u *userAPI) Ping(ctx context.Context, req *api.PingRequest) (*api.PingResponse, error) {
	return &api.PingResponse{
		Message: "pong",
	}, nil
}

// CreateUser - создает нового пользователя
func (u *userAPI) CreateUser(ctx context.Context, req *api.CreateUserRequest) (*api.CreateUserResponse, error) {
	// Проверяем входные параметры
	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}
	if req.FirstName == "" {
		return nil, status.Error(codes.InvalidArgument, "first_name is required")
	}

	// Создаем пользователя через сервис
	user, err := u.userService.CreateUser(req.Email, req.Password, req.FirstName, req.LastName)
	if err != nil {
		if errors.Is(err, model.ErrInvalidEmail) {
			return nil, status.Error(codes.InvalidArgument, "invalid email")
		}
		if errors.Is(err, model.ErrInvalidPassword) {
			return nil, status.Error(codes.InvalidArgument, "invalid password")
		}
		if errors.Is(err, model.ErrInvalidName) {
			return nil, status.Error(codes.InvalidArgument, "invalid name")
		}
		if errors.Is(err, model.ErrUserAlreadyExists) {
			return nil, status.Error(codes.AlreadyExists, "user already exists")
		}
		return nil, status.Error(codes.Internal, "failed to create user")
	}

	// Возвращаем ответ
	return &api.CreateUserResponse{
		UserId:    user.ID.String(),
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
	}, nil
}

// GetUser - получает информацию о пользователе
func (u *userAPI) GetUser(ctx context.Context, req *api.GetUserRequest) (*api.GetUserResponse, error) {
	// Проверяем входные параметры
	if req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// Преобразуем строковый идентификатор пользователя в UUID
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id format")
	}

	// Получаем пользователя через сервис
	user, err := u.userService.GetUser(userID)
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "failed to get user")
	}

	// Возвращаем ответ
	return &api.GetUserResponse{
		UserId:    user.ID.String(),
		Email:     user.Email,
		FirstName: user.FirstName,
		LastName:  user.LastName,
		CreatedAt: user.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: user.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}, nil
}

// UpdateUser - обновляет информацию о пользователе
func (u *userAPI) UpdateUser(ctx context.Context, req *api.UpdateUserRequest) (*api.UpdateUserResponse, error) {
	// Проверяем входные параметры
	if req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// Преобразуем строковый идентификатор пользователя в UUID
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id format")
	}

	// Подготавливаем параметры для обновления
	var email, firstName, lastName *string
	if req.Email != "" {
		email = &req.Email
	}
	if req.FirstName != "" {
		firstName = &req.FirstName
	}
	if req.LastName != "" {
		lastName = &req.LastName
	}

	// Обновляем пользователя через сервис
	err = u.userService.UpdateUser(userID, email, firstName, lastName)
	if err != nil {
		if errors.Is(err, model.ErrInvalidEmail) {
			return nil, status.Error(codes.InvalidArgument, "invalid email")
		}
		if errors.Is(err, model.ErrInvalidName) {
			return nil, status.Error(codes.InvalidArgument, "invalid name")
		}
		if errors.Is(err, model.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		if errors.Is(err, model.ErrUserAlreadyExists) {
			return nil, status.Error(codes.AlreadyExists, "user already exists")
		}
		return nil, status.Error(codes.Internal, "failed to update user")
	}

	// Возвращаем ответ
	return &api.UpdateUserResponse{
		Success: true,
	}, nil
}

// DeleteUser - удаляет пользователя
func (u *userAPI) DeleteUser(ctx context.Context, req *api.DeleteUserRequest) (*api.DeleteUserResponse, error) {
	// Проверяем входные параметры
	if req.UserId == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}

	// Преобразуем строковый идентификатор пользователя в UUID
	userID, err := uuid.Parse(req.UserId)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id format")
	}

	// Удаляем пользователя через сервис
	err = u.userService.DeleteUser(userID)
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			return nil, status.Error(codes.NotFound, "user not found")
		}
		return nil, status.Error(codes.Internal, "failed to delete user")
	}

	// Возвращаем ответ
	return &api.DeleteUserResponse{
		Success: true,
	}, nil
}

// AuthenticateUser - аутентифицирует пользователя
func (u *userAPI) AuthenticateUser(ctx context.Context, req *api.AuthenticateUserRequest) (*api.AuthenticateUserResponse, error) {
	// Проверяем входные параметры
	if req.Email == "" {
		return nil, status.Error(codes.InvalidArgument, "email is required")
	}
	if req.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}

	// Аутентифицируем пользователя через сервис
	user, err := u.userService.AuthenticateUser(req.Email, req.Password)
	if err != nil {
		if errors.Is(err, model.ErrInvalidEmail) {
			return nil, status.Error(codes.InvalidArgument, "invalid email")
		}
		if errors.Is(err, model.ErrInvalidPassword) {
			return nil, status.Error(codes.InvalidArgument, "invalid password")
		}
		if errors.Is(err, service.ErrInvalidCredentials) {
			return &api.AuthenticateUserResponse{
				Authenticated: false,
			}, nil
		}
		return nil, status.Error(codes.Internal, "failed to authenticate user")
	}

	// Возвращаем ответ
	return &api.AuthenticateUserResponse{
		Authenticated: true,
		UserId:        user.ID.String(),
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