package application

import (
	"context"
	"time"

	"github.com/google/uuid"

	"user/pkg/domain/model"
	"user/pkg/domain/service"
)

type UserService interface {
	CreateUser(ctx context.Context, login, email string, tg *string) (uuid.UUID, error)
	UpdateUser(ctx context.Context, userID uuid.UUID, login, email string, tg *string) error
	DeleteUser(ctx context.Context, userID uuid.UUID) error
}

type userService struct {
	domainService service.User
}

func NewUserService(domainService service.User) UserService {
	return &userService{
		domainService: domainService,
	}
}

func (s *userService) CreateUser(ctx context.Context, login, email string, tg *string) (uuid.UUID, error) {
	return s.domainService.CreateUser(ctx, login, email, tg)
}

func (s *userService) UpdateUser(ctx context.Context, userID uuid.UUID, login, email string, tg *string) error {
	return s.domainService.UpdateUser(ctx, userID, login, email, tg)
}

func (s *userService) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	return s.domainService.DeleteUser(ctx, userID)
}

func fromDomainUser(domainUser *model.User) *User {
	if domainUser == nil {
		return nil
	}
	
	return &User{
		ID:        domainUser.ID,
		Login:     domainUser.Login,
		Email:     domainUser.Email,
		Tg:        domainUser.Tg,
		CreatedAt: domainUser.CreatedAt,
		UpdatedAt: domainUser.UpdatedAt,
		DeletedAt: domainUser.DeletedAt,
	}
}

type User struct {
	ID        uuid.UUID
	Login     string
	Email     string
	Tg        *string
	CreatedAt time.Time
	UpdatedAt time.Time
	DeletedAt *time.Time
}