package main

import (
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
)

// migrate - создает команду для миграции базы данных
func migrate(
	config *config,
	logger *log.Logger,
) *cli.Command {
	return &cli.Command{
		Name:  "migrate",
		Usage: "Runs database migrations",
		Action: func(c *cli.Context) error {
			// Подключаемся к базе данных
			db, err := sql.Open("mysql", config.DatabaseURL)
			if err != nil {
				return errors.Wrap(err, "failed to open database connection")
			}
			defer db.Close()

			// Выполняем миграции
			if err := runMigrations(db, logger); err != nil {
				return errors.Wrap(err, "failed to run migrations")
			}

			logger.Info("Migrations completed successfully")
			return nil
		},
	}
}

// runMigrations - выполняет миграции базы данных
func runMigrations(db *sql.DB, logger *log.Logger) error {
	logger.Info("Starting database migrations...")
	
	// Создаем таблицу notifications, если она не существует
	createNotificationsTable := `
	CREATE TABLE IF NOT EXISTS notifications (
		id VARCHAR(36) PRIMARY KEY,
		recipient VARCHAR(255) NOT NULL,
		subject VARCHAR(255),
		content TEXT NOT NULL,
		type VARCHAR(50) NOT NULL,
		status VARCHAR(50) NOT NULL DEFAULT 'pending',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		sent_at TIMESTAMP NULL
	)`
	
	_, err := db.Exec(createNotificationsTable)
	if err != nil {
		return errors.Wrap(err, "failed to create notifications table")
	}
	
	logger.Info("Notifications table created or already exists")
	
	return nil
}