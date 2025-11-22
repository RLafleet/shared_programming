package main

import (
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
)

// ConnectionsContainer holds all database connections
type ConnectionsContainer struct {
	db   *sql.DB
	once sync.Once
}

// NewConnectionsContainer creates a new connections container
func NewConnectionsContainer() *ConnectionsContainer {
	return &ConnectionsContainer{}
}

// GetDB returns the database connection
func (c *ConnectionsContainer) GetDB(dataSourceName string) (*sql.DB, error) {
	var err error

	c.once.Do(func() {
		// Open the database connection
		c.db, err = sql.Open("mysql", dataSourceName)
		if err != nil {
			log.Printf("Failed to open database connection: %v", err)
			return
		}

		// Test the connection
		if err = c.db.Ping(); err != nil {
			log.Printf("Failed to ping database: %v", err)
			return
		}

		// Set connection pool settings
		c.db.SetMaxOpenConns(25)
		c.db.SetMaxIdleConns(25)
		c.db.SetConnMaxLifetime(5 * time.Minute)

		fmt.Println("Database connection established successfully")
	})

	if err != nil {
		return nil, fmt.Errorf("failed to initialize database connection: %w", err)
	}

	return c.db, nil
}

// Close closes all connections
func (c *ConnectionsContainer) Close() error {
	if c.db != nil {
		return c.db.Close()
	}
	return nil
}