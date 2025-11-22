package main

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/pkg/errors"
	"github.com/pressly/goose/v3"
	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
	_ "github.com/go-sql-driver/mysql"
)

// migrate creates the CLI command for running database migrations
func migrate(
	config *config,
	logger *log.Logger,
	connectionsContainer *ConnectionsContainer,
) *cli.Command {
	return &cli.Command{
		Name:  "migrate",
		Usage: "Apply database migrations",
		Action: func(_ *cli.Context) error {
			// Get database connection
			db, err := connectionsContainer.GetDB(config.DatabaseURL)
			if err != nil {
				return errors.Wrap(err, "failed to get database connection")
			}

			// Run migrations
			if err := runMigrations(db); err != nil {
				return fmt.Errorf("migration failed: %w", err)
			}

			logger.Infof("Migrations applied successfully")
			return nil
		},
	}
}

// runMigrations runs database migrations
func runMigrations(db *sql.DB) error {
	// Get the current directory
	currentDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get current directory: %w", err)
	}

	// Construct the path to migrations
	migrationsPath := filepath.Join(currentDir, "data", "migrations")

	// Check if migrations directory exists
	if _, err := os.Stat(migrationsPath); os.IsNotExist(err) {
		return fmt.Errorf("migrations directory does not exist: %s", migrationsPath)
	}

	// Set the database connection for goose
	goose.SetBaseFS(nil)

	// Run migrations
	if err := goose.Run("up", db, migrationsPath); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	fmt.Println("Migrations completed successfully")
	return nil
}