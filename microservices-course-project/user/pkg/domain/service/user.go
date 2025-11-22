package service

import (
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"user/pkg/domain/model"
)

// Определение ошибок, специфичных для сервиса пользователей
var (
	ErrInvalidCredentials = errors.New("invalid credentials") // Недопустимые учетные данные
)

// User - интерфейс сервиса пользователей
type User interface {
	// CreateUser - создает нового пользователя
	CreateUser(email, password, firstName, lastName string) (*model.User, error)
	
	// GetUser - получает информацию о пользователе
	GetUser(userID uuid.UUID) (*model.User, error)
	
	// UpdateUser - обновляет информацию о пользователе
	UpdateUser(userID uuid.UUID, email, firstName, lastName *string) error
	
	// DeleteUser - удаляет пользователя
	DeleteUser(userID uuid.UUID) error
	
	// AuthenticateUser - аутентифицирует пользователя
	AuthenticateUser(email, password string) (*model.User, error)
}

// userService - реализация сервиса пользователей
type userService struct {
	repo model.UserRepository
}

// NewUserService - создает новый экземпляр сервиса пользователей
func NewUserService(repo model.UserRepository) User {
	return &userService{
		repo: repo,
	}
}

// CreateUser - создает нового пользователя
func (u *userService) CreateUser(email, password, firstName, lastName string) (*model.User, error) {
	// Валидация входных данных
	if email == "" || !isValidEmail(email) {
		return nil, model.ErrInvalidEmail
	}
	
	if password == "" || len(password) < 6 {
		return nil, model.ErrInvalidPassword
	}
	
	if firstName == "" || lastName == "" {
		return nil, model.ErrInvalidName
	}

	// Проверяем, существует ли пользователь с таким email
	_, err := u.repo.FindByEmail(email)
	if err == nil {
		// Пользователь уже существует
		return nil, model.ErrUserAlreadyExists
	}
	
	// Если ошибка не ErrUserNotFound, значит произошла другая ошибка
	if !errors.Is(err, model.ErrUserNotFound) {
		return nil, err
	}

	// Хэшируем пароль
	passwordHash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}

	// Генерируем новый уникальный идентификатор для пользователя
	userID, err := u.repo.NextID()
	if err != nil {
		return nil, err
	}

	// Создаем нового пользователя
	currentTime := time.Now()
	user := &model.User{
		ID:           userID,
		Email:        email,
		PasswordHash: passwordHash,
		FirstName:    firstName,
		LastName:     lastName,
		CreatedAt:    currentTime,
		UpdatedAt:    currentTime,
	}

	// Сохраняем пользователя в репозитории
	err = u.repo.Store(user)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// GetUser - получает информацию о пользователе
func (u *userService) GetUser(userID uuid.UUID) (*model.User, error) {
	// Ищем пользователя в репозитории
	user, err := u.repo.Find(userID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

// UpdateUser - обновляет информацию о пользователе
func (u *userService) UpdateUser(userID uuid.UUID, email, firstName, lastName *string) error {
	// Получаем пользователя из репозитория
	user, err := u.repo.Find(userID)
	if err != nil {
		return err
	}

	// Обновляем поля, если они переданы
	if email != nil {
		if *email == "" || !isValidEmail(*email) {
			return model.ErrInvalidEmail
		}
		
		// Проверяем, не используется ли этот email другим пользователем
		existingUser, err := u.repo.FindByEmail(*email)
		if err == nil && existingUser.ID != userID {
			// Email уже используется другим пользователем
			return model.ErrUserAlreadyExists
		}
		
		user.Email = *email
	}
	
	if firstName != nil {
		if *firstName == "" {
			return model.ErrInvalidName
		}
		user.FirstName = *firstName
	}
	
	if lastName != nil {
		if *lastName == "" {
			return model.ErrInvalidName
		}
		user.LastName = *lastName
	}

	// Обновляем время изменения
	user.UpdatedAt = time.Now()

	// Сохраняем изменения в репозитории
	err = u.repo.Store(user)
	if err != nil {
		return err
	}

	return nil
}

// DeleteUser - удаляет пользователя
func (u *userService) DeleteUser(userID uuid.UUID) error {
	// Удаляем пользователя через репозиторий
	err := u.repo.Delete(userID)
	if err != nil {
		return err
	}

	return nil
}

// AuthenticateUser - аутентифицирует пользователя
func (u *userService) AuthenticateUser(email, password string) (*model.User, error) {
	// Проверяем входные параметры
	if email == "" || !isValidEmail(email) {
		return nil, model.ErrInvalidEmail
	}
	
	if password == "" {
		return nil, model.ErrInvalidPassword
	}

	// Ищем пользователя по email
	user, err := u.repo.FindByEmail(email)
	if err != nil {
		if errors.Is(err, model.ErrUserNotFound) {
			// Пользователь не найден, возвращаем ошибку аутентификации
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}

	// Проверяем пароль
	err = checkPassword(user.PasswordHash, password)
	if err != nil {
		// Неверный пароль
		return nil, ErrInvalidCredentials
	}

	return user, nil
}

// hashPassword - хэширует пароль с использованием bcrypt
func hashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashedPassword), nil
}

// checkPassword - проверяет пароль против хэша
func checkPassword(hash, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}

// isValidEmail - проверяет валидность email адреса (простая проверка)
func isValidEmail(email string) bool {
	// Простая проверка на наличие @ и точки
	for i, char := range email {
		if char == '@' && i > 0 && i < len(email)-1 {
			// Проверяем, есть ли точка после @
			for j := i + 1; j < len(email); j++ {
				if email[j] == '.' && j < len(email)-1 {
					return true
				}
			}
		}
	}
	return false
}