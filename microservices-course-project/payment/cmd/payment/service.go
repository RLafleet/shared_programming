package main

import (
	"context"
	"fmt"
	"net"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
	"google.golang.org/grpc"
	pb "payment/pkg/infrastructure/transport/paymentinternal"
	"payment/pkg/infrastructure/transport"
)

const shutdownTimeout = 30 * time.Second

// runService creates the CLI command for running the service
func runService(
	config *config,
	logger *log.Logger,
	connectionsContainer *ConnectionsContainer,
) *cli.Command {
	return &cli.Command{
		Name:  "service",
		Usage: "Runs the gRPC service",
		Action: func(c *cli.Context) error {
			// Get database connection
			db, err := connectionsContainer.GetDB(config.DatabaseURL)
			if err != nil {
				return errors.Wrap(err, "failed to get database connection")
			}

			// Create dependency container
			container := NewContainer(db)

			// Start gRPC server
			return startGRPCServer(c.Context, config, logger, container)
		},
	}
}

// startGRPCServer starts the gRPC server
func startGRPCServer(
	ctx context.Context,
	config *config,
	logger *log.Logger,
	container *Container,
) error {
	// Create a listener on the specified port
	listener, err := net.Listen("tcp", config.ServeGRPCAddress)
	if err != nil {
		return fmt.Errorf("failed to listen on %s: %w", config.ServeGRPCAddress, err)
	}

	// Create a gRPC server
	grpcServer := grpc.NewServer()

	// Create and register the payment server
	paymentServer := transport.NewPaymentServer(container.PaymentService)
	// Register the service with the gRPC server
	pb.RegisterPaymentInternalServiceServer(grpcServer, paymentServer)

	logger.Infof("gRPC server listening on %s", config.ServeGRPCAddress)

	// Handle graceful shutdown
	go func() {
		<-ctx.Done()
		logger.Info("Shutting down gRPC server...")
		grpcServer.GracefulStop()
	}()

	// Start serving
	if err := grpcServer.Serve(listener); err != nil {
		return fmt.Errorf("failed to serve gRPC: %w", err)
	}

	return nil
}