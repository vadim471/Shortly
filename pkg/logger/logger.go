package logger

import (
	"log/slog"
	"os"
)

// New создает новый экземпляр логгера slog.
// Принимает уровень логирования в виде строки.
func New(level string) *slog.Logger {
	var logLevel slog.Level

	switch level {
	case "debug":
		logLevel = slog.LevelDebug
	case "info":
		logLevel = slog.LevelInfo
	case "warn":
		logLevel = slog.LevelWarn
	case "error":
		logLevel = slog.LevelError
	default:
		logLevel = slog.LevelInfo
	}

	// Создаем хендлер, который будет писать логи в формате JSON в stdout (стандартный вывод)
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: logLevel,
	})

	// Создаем сам логгер
	logger := slog.New(handler)

	return logger
}
