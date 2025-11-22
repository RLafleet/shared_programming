package main

import (
	"fmt"
	"os"
	"strconv"
)

// config - структура для хранения конфигурации приложения
type config struct {
	ServeGRPCAddress string // Адрес для gRPC сервера
	LogLevel         string // Уровень логгирования
	DatabaseURL      string // URL для подключения к базе данных
}

// parseEnv - функция для парсинга переменных окружения
func parseEnv() (*config, error) {
	// Получаем уровень логгирования из переменной окружения или используем значение по умолчанию
	logLevel := getEnvOrDefault("LOG_LEVEL", "info")
	
	// Получаем адрес gRPC сервера из переменной окружения или используем значение по умолчанию
	serveGRPCAddress := getEnvOrDefault("SERVE_GRPC_ADDRESS", ":50055")
	
	// Получаем URL базы данных из переменной окружения
	databaseURL := os.Getenv("DATABASE_URL")
	if databaseURL == "" {
		return nil, fmt.Errorf("DATABASE_URL is required")
	}

	return &config{
		ServeGRPCAddress: serveGRPCAddress,
		LogLevel:         logLevel,
		DatabaseURL:      databaseURL,
	}, nil
}

// getEnvOrDefault - вспомогательная функция для получения значения переменной окружения
// или значения по умолчанию, если переменная не установлена
func getEnvOrDefault(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

// getIntEnvOrDefault - вспомогательная функция для получения целочисленного значения переменной окружения
func getIntEnvOrDefault(key string, defaultValue int) int {
	valueStr := os.Getenv(key)
	if valueStr == "" {
		return defaultValue
	}
	
	value, err := strconv.Atoi(valueStr)
	if err != nil {
		return defaultValue
	}
	
	return value
}