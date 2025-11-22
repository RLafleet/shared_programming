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
const appID = "notification"

// multiCloser - структура для управления закрытием нескольких ресурсов
type multiCloser struct {
	closers []interface{ Close() error }
}

// Add - добавляет ресурс для закрытия
func (m *multiCloser) Add(closer interface{ Close() error }) {
	m.closers = append(m.closers, closer)
}

// Close - закрывает все добавленные ресурсы
func (m *multiCloser) Close() error {
	var firstErr error
	
	// Закрываем все ресурсы в обратном порядке
	for i := len(m.closers) - 1; i >= 0; i-- {
		closer := m.closers[i]
		if err := closer.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	
	return firstErr
}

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
	// Создаем объект для закрытия ресурсов
	closer := &multiCloser{}
	defer func() {
		// Закрываем все ресурсы при завершении функции
		if closeErr := closer.Close(); closeErr != nil {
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
			service(config, logger, closer), // Команда для запуска сервиса
			migrate(config, logger),         // Команда для миграции базы данных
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