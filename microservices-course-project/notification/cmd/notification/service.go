package main

import (
	"context"
	"net"
	"time"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
	"google.golang.org/grpc"

	api "notification/pkg/infrastructure/transport/notificationinternal"
	"notification/pkg/infrastructure/transport"
)

const shutdownTimeout = 30 * time.Second

// service - создает команду для запуска gRPC сервиса
func service(
	config *config,
	logger *log.Logger,
	closer *multiCloser,
) *cli.Command {
	return &cli.Command{
		Name:  "service",
		Usage: "Runs the gRPC service",
		Action: func(c *cli.Context) error {
			// Создаем подключения к внешним сервисам
			connContainer, err := newConnectionsContainer(config, logger, closer)
			if err != nil {
				return errors.Wrap(err, "failed to init connections")
			}

			// Создаем контейнер зависимостей
			container, err := newDependencyContainer(config, connContainer)
			if err != nil {
				return errors.Wrap(err, "failed to init dependencies")
			}
			
			// Запускаем gRPC сервер
			return startGRPCServer(c.Context, config, logger, container)
		},
	}
}

// startGRPCServer - запускает gRPC сервер
func startGRPCServer(
	ctx context.Context,
	config *config,
	logger *log.Logger,
	container *dependencyContainer,
) error {
	// Создаем новый gRPC сервер с интерцепторами
	grpcServer := grpc.NewServer(grpc.UnaryInterceptor(makeGrpcUnaryInterceptor(logger)))

	// Регистрируем наш сервис в gRPC сервере
	api.RegisterNotificationInternalServiceServer(grpcServer, container.notificationAPI)

	// Создаем слушатель для TCP соединений
	listener, err := net.Listen("tcp", config.ServeGRPCAddress)
	if err != nil {
		return errors.Wrapf(err, "failed to listen on %s", config.ServeGRPCAddress)
	}
	
	logger.Infof("gRPC server listening on %s", config.ServeGRPCAddress)

	// Канал для получения ошибок от сервера
	errCh := make(chan error, 1)
	
	// Запускаем сервер в отдельной горутине
	go func() {
		errCh <- grpcServer.Serve(listener)
	}()

	// Ожидаем либо ошибку от сервера, либо сигнал завершения
	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		logger.Infof("Shutdown signal received, stopping gRPC server...")
		shutdownGRPCServer(grpcServer, logger)
		return nil
	}
}

// shutdownGRPCServer - корректно завершает работу gRPC сервера
func shutdownGRPCServer(server *grpc.Server, logger *log.Logger) {
	// Канал для уведомления о завершении работы
	done := make(chan struct{})
	
	// Запускаем graceful stop в отдельной горутине
	go func() {
		server.GracefulStop()
		close(done)
	}()

	// Ожидаем завершение работы или таймаут
	select {
	case <-done:
		logger.Infof("gRPC server stopped gracefully")
	case <-time.After(shutdownTimeout):
		logger.Warnf("Graceful shutdown timed out after %v, forcing stop", shutdownTimeout)
		server.Stop()
	}
}

// makeGrpcUnaryInterceptor - создает интерцептор для gRPC сервера
func makeGrpcUnaryInterceptor(logger *log.Logger) grpc.UnaryServerInterceptor {
	// Создаем интерцептор для логгирования
	loggerInterceptor := transport.MakeLoggerServerInterceptor(logger)
	
	// Создаем интерцептор для обработки ошибок
	errorInterceptor := transport.ErrorInterceptor{Logger: logger}
	
	// Возвращаем комбинированный интерцептор
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (resp interface{}, err error) {
		// Сначала обрабатываем запрос через логгер
		resp, err = loggerInterceptor(ctx, req, info, handler)
		
		// Затем обрабатываем ошибки
		return resp, errorInterceptor.TranslateGRPCError(err)
	}
}