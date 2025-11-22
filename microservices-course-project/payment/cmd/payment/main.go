package main

import (
	"context"
	stdlog "log"
	"os"
	"os/signal"
	"syscall"

	"github.com/pkg/errors"
	log "github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"
)

// appID используется как префикс для env-переменных
const appID = "payment"

// main - точка входа в приложение
func main() {
	// Создаем контекст, который будет отменен при получении сигнала прерывания
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Парсим переменные окружения
	cnf, err := parseEnv()
	if err != nil {
		stdlog.Fatal(err)
	}
	
	// Инициализируем логгер
	logger, err := initLogger(cnf.LogLevel)
	if err != nil {
		stdlog.Fatal("failed to initialize logger")
	}

	// Запускаем основное приложение
	err = runApp(ctx, cnf, logger)
	switch errors.Cause(err) {
	case nil:
		logger.Infof("call finished")
	default:
		logger.Fatal(err)
	}
}

// runApp - основная функция запуска приложения
func runApp(
	ctx context.Context,
	config *config,
	logger *log.Logger,
) (err error) {
	// Создаем контейнер подключений
	connectionsContainer := NewConnectionsContainer()
	defer func() {
		// Закрываем все подключения при завершении функции
		if closeErr := connectionsContainer.Close(); closeErr != nil {
			err = errors.Wrap(err, closeErr.Error())
			if err == nil {
				err = closeErr
			}
		}
	}()

	// Создаем CLI приложение с командами
	app := cli.App{
		Name: appID,
		Commands: []*cli.Command{
			runService(config, logger, connectionsContainer), // Команда для запуска сервиса
			migrate(config, logger, connectionsContainer),         // Команда для миграции базы данных
		},
	}

	// Запускаем CLI приложение
	return app.RunContext(ctx, os.Args)
}

// initLogger - инициализация логгера
func initLogger(level string) (*log.Logger, error) {
	// Парсим уровень логгирования
	lvl, err := log.ParseLevel(level)
	if err != nil {
		return nil, err
	}

	// Создаем новый логгер
	logger := log.New()
	logger.SetLevel(lvl)
	// Устанавливаем формат JSON для логов
	logger.SetFormatter(&log.JSONFormatter{
		TimestampFormat: "2006-01-02T15:04:05.000Z07:00",
	})

	return logger, nil
}