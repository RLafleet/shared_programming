package main

import (
	// Импортируем наши внутренние пакеты
	notificationDomain "notification/pkg/domain/service"
	notificationRepo "notification/pkg/infrastructure/repository"
	"notification/pkg/infrastructure/transport"
	api "notification/pkg/infrastructure/transport/notificationinternal"
)

// dependencyContainer - контейнер для управления зависимостями
type dependencyContainer struct {
	// Сервисы доменного уровня
	notificationService notificationDomain.Notification
	
	// Транспортный слой
	notificationAPI api.NotificationInternalServiceServer
}

// newDependencyContainer - создает новый контейнер зависимостей
func newDependencyContainer(
	config *config,
	connections *connectionsContainer,
) (*dependencyContainer, error) {
	// Создаем репозиторий для работы с уведомлениями
	notificationRepository := notificationRepo.NewNotificationRepository(connections.db)
	
	// Создаем сервис для работы с уведомлениями
	notificationService := notificationDomain.NewNotificationService(notificationRepository)
	
	// Создаем API для работы с уведомлениями
	notificationAPI := transport.NewNotificationAPI(notificationService)
	
	return &dependencyContainer{
		notificationService: notificationService,
		notificationAPI:     notificationAPI,
	}, nil
}