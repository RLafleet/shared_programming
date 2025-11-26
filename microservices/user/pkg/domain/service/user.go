package service

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"

	"user/pkg/domain/model"
)

type Event interface {
	Type() string
}

type EventDispatcher interface {
	Dispatch(ctx context.Context, event Event) error
}

type User interface {
	CreateUser(ctx context.Context, login, email string, tg *string) (uuid.UUID, error)
	UpdateUser(ctx context.Context, userID uuid.UUID, login, email string, tg *string) error
	DeleteUser(ctx context.Context, userID uuid.UUID) error
}

func NewUserService(repo model.UserRepository, dispatcher EventDispatcher) User {
	return &userService{
		repo:       repo,
		dispatcher: dispatcher,
	}
}

type userService struct {
	repo       model.UserRepository
	dispatcher EventDispatcher
}

func (s *userService) checkIfLoginExists(ctx context.Context, login string) error {
	_, err := s.repo.FindByLogin(ctx, login)
	if err != nil && !errors.Is(err, model.ErrUserNotFound) {
		return err
	}
	if err == nil {
		return model.ErrLoginExists
	}
	return nil
}

func (s *userService) checkIfEmailExists(ctx context.Context, email string) error {
	_, err := s.repo.FindByEmail(ctx, email)
	if err != nil && !errors.Is(err, model.ErrUserNotFound) {
		return err
	}
	if err == nil {
		return model.ErrEmailExists
	}
	return nil
}

func (s *userService) CreateUser(ctx context.Context, login, email string, tg *string) (uuid.UUID, error) {
	if err := s.checkIfLoginExists(ctx, login); err != nil {
		return uuid.Nil, err
	}

	if err := s.checkIfEmailExists(ctx, email); err != nil {
		return uuid.Nil, err
	}

	userID, err := s.repo.NextID()
	if err != nil {
		return uuid.Nil, err
	}

	currentTime := time.Now()
	user := &model.User{
		ID:        userID,
		Login:     login,
		Email:     email,
		Tg:        tg,
		CreatedAt: currentTime,
		UpdatedAt: currentTime,
	}

	if err := s.repo.Store(ctx, user); err != nil {
		return uuid.Nil, err
	}

	return userID, s.dispatcher.Dispatch(ctx, model.UserCreated{
		UserID: userID,
		Login:  login,
		Email:  email,
	})
}

func (s *userService) UpdateUser(ctx context.Context, userID uuid.UUID, login, email string, tg *string) error {
	user, err := s.repo.Find(ctx, userID)
	if err != nil {
		return err
	}

	if user.Login != login {
		existingUser, err := s.repo.FindByLogin(ctx, login)
		if err != nil && !errors.Is(err, model.ErrUserNotFound) {
			return err
		}
		if err == nil && existingUser.ID != userID {
			return model.ErrLoginExists
		}
		user.Login = login
	}

	if user.Email != email {
		existingUser, err := s.repo.FindByEmail(ctx, email)
		if err != nil && !errors.Is(err, model.ErrUserNotFound) {
			return err
		}
		if err == nil && existingUser.ID != userID {
			return model.ErrEmailExists
		}
		user.Email = email
	}

	user.Tg = tg
	user.UpdatedAt = time.Now()

	if err := s.repo.Store(ctx, user); err != nil {
		return err
	}

	return s.dispatcher.Dispatch(ctx, model.UserUpdated{
		UserID: userID,
	})
}

func (s *userService) DeleteUser(ctx context.Context, userID uuid.UUID) error {
	if err := s.repo.Delete(ctx, userID); err != nil {
		return err
	}

	return s.dispatcher.Dispatch(ctx, model.UserDeleted{
		UserID: userID,
	})
}