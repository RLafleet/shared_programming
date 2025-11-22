package main

import (
	"database/sql"
	"fmt"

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
	
	// Создаем таблицу orders, если она не существует
	createOrdersTable := `
	CREATE TABLE IF NOT EXISTS orders (
		id VARCHAR(36) PRIMARY KEY,
		customer_id VARCHAR(36) NOT NULL,
		status VARCHAR(20) NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		deleted_at TIMESTAMP NULL
	)`
	
	_, err := db.Exec(createOrdersTable)
	if err != nil {
		return errors.Wrap(err, "failed to create orders table")
	}
	
	logger.Info("Orders table created or already exists")
	
	// Создаем таблицу order_items, если она не существует
	createOrderItemsTable := `
	CREATE TABLE IF NOT EXISTS order_items (
		id VARCHAR(36) PRIMARY KEY,
		order_id VARCHAR(36) NOT NULL,
		product_id VARCHAR(36) NOT NULL,
		price DECIMAL(10, 2) NOT NULL,
		quantity INT NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
		FOREIGN KEY (order_id) REFERENCES orders(id)
	)`
	
	_, err = db.Exec(createOrderItemsTable)
	if err != nil {
		return errors.Wrap(err, "failed to create order_items table")
	}
	
	logger.Info("Order items table created or already exists")
	
	return nil
}