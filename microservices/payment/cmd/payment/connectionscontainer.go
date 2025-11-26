package main

import (
	"fmt"

	"github.com/jmoiron/sqlx"
	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	
	"gitea.xscloud.ru/xscloud/golib/pkg/infrastructure/amqp"
)

func newConnectionsContainer(
	config *config,
	logger *log.Logger,
	multiCloser *multiCloser,
) (container *connectionsContainer, err error) {
	containerBuilder := func() error {
		container = &connectionsContainer{}

		db, err := initMySQL(config)
		if err != nil {
			return fmt.Errorf("failed to init DB for migrations: %w", err)
		}
		defer db.Close()

		if err = applyMigrations(db.DB, pathToMigrations); err != nil {
			return fmt.Errorf("migration failed: %w", err)
		}
		log.Infof("Migrations applied successfully")
		multiCloser.Add(db)
		container.db = db

		amqpClient, err := amqp.NewClient(amqp.Config{
			URL: config.AMQPURL,
		})
		if err != nil {
			return fmt.Errorf("failed to init AMQP client: %w", err)
		}
		multiCloser.Add(amqpClient)
		container.amqpClient = amqpClient

		testConnection, err := grpc.NewClient(
			config.TestGRPCAddress,
			grpc.WithTransportCredentials(insecure.NewCredentials()),
		)
		if err != nil {
			return err
		}

		multiCloser.Add(testConnection)
		container.testConnection = testConnection

		return nil
	}

	return container, containerBuilder()
}

type connectionsContainer struct {
	db             *sqlx.DB
	amqpClient     amqp.Client
	testConnection grpc.ClientConnInterface
}

func initMySQL(cfg *config) (db *sqlx.DB, err error) {
	db, err = sqlx.Connect("mysql", cfg.buildDSN())
	if err != nil || db == nil {
		return nil, fmt.Errorf("failed to connect to MySQL: %w", err)
	}
	db.SetMaxOpenConns(cfg.DBMaxConn)

	defer func() {
		if err != nil {
			db.Close()
		}
	}()

	return db, nil
}