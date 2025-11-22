package main

import (
	"database/sql"

	"github.com/pkg/errors"
	
	// Импортируем наши внутренние пакеты
	userDomain "user/pkg/domain/service"
	userRepo "user/pkg/infrastructure/repository"
	"user/pkg/infrastructure/transport"
	api "user/pkg/infrastructure/transport/userinternal"
)

// dependencyContainer - контейнер для управления зависимостями
type dependencyContainer struct {
	// Сервисы доменного уровня
	userService userDomain.User
	
	// Транспортный слой
	userAPI api.UserInternalServiceServer
}

// newDependencyContainer - создает новый контейнер зависимостей
func newDependencyContainer(
	config *config,
	connections *connectionsContainer,
) (*dependencyContainer, error) {
	// Создаем репозиторий для работы с пользователями
	userRepository := userRepo.NewUserRepository(connections.db)
	
	// Создаем сервис для работы с пользователями
	userService := userDomain.NewUserService(userRepository)
	
	// Создаем API для работы с пользователями
	userAPI := transport.NewUserAPI(userService)
	
	return &dependencyContainer{
		userService: userService,
		userAPI:     userAPI,
	}, nil
}