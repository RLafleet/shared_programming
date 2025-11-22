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
	
	// Создаем таблицу products, если она не существует
	createProductsTable := `
	CREATE TABLE IF NOT EXISTS products (
		id VARCHAR(36) PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		description TEXT,
		price DECIMAL(10, 2) NOT NULL,
		quantity INT NOT NULL DEFAULT 0,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
	)`
	
	_, err := db.Exec(createProductsTable)
	if err != nil {
		return errors.Wrap(err, "failed to create products table")
	}
	
	logger.Info("Products table created or already exists")
	
	return nil
}