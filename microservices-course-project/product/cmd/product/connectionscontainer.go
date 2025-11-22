package main

import (
	"database/sql"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	_ "github.com/go-sql-driver/mysql"
)

// connectionsContainer - контейнер для хранения подключений к внешним сервисам
type connectionsContainer struct {
	db *sql.DB // Подключение к базе данных
}

// newConnectionsContainer - создает новый контейнер подключений
func newConnectionsContainer(
	config *config,
	logger *log.Logger,
	closer *multiCloser,
) (*connectionsContainer, error) {
	// Подключаемся к базе данных
	db, err := sql.Open("mysql", config.DatabaseURL)
	if err != nil {
		return nil, errors.Wrap(err, "failed to open database connection")
	}
	
	// Добавляем подключение к списку ресурсов для закрытия
	closer.Add(db)
	
	// Проверяем подключение к базе данных
	if err := db.Ping(); err != nil {
		return nil, errors.Wrap(err, "failed to ping database")
	}
	
	logger.Info("Successfully connected to database")
	
	return &connectionsContainer{
		db: db,
	}, nil
}