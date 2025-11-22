package model

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

// Определение ошибок, которые могут возникнуть при работе с пользователями
var (
	ErrUserNotFound     = errors.New("user not found")      // Пользователь не найден
	ErrUserAlreadyExists = errors.New("user already exists") // Пользователь уже существует
	ErrInvalidEmail     = errors.New("invalid email")      // Недопустимый email
	ErrInvalidPassword  = errors.New("invalid password")   // Недопустимый пароль
	ErrInvalidName      = errors.New("invalid name")       // Недопустимое имя
)

// User - основная сущность пользователя
type User struct {
	ID           uuid.UUID // Уникальный идентификатор пользователя
	Email        string    // Email пользователя
	PasswordHash string    // Хэш пароля пользователя
	FirstName    string    // Имя пользователя
	LastName     string    // Фамилия пользователя
	CreatedAt    time.Time // Время создания пользователя
	UpdatedAt    time.Time // Время последнего обновления пользователя
}

// UserRepository - интерфейс для работы с репозиторием пользователей
// Этот интерфейс определяет контракт для всех реализаций репозитория пользователей
type UserRepository interface {
	// NextID - генерирует следующий уникальный идентификатор
	NextID() (uuid.UUID, error)
	
	// Store - сохраняет пользователя в хранилище
	Store(user *User) error
	
	// Find - находит пользователя по идентификатору
	Find(id uuid.UUID) (*User, error)
	
	// FindByEmail - находит пользователя по email
	FindByEmail(email string) (*User, error)
	
	// Delete - удаляет пользователя по идентификатору
	Delete(id uuid.UUID) error
}