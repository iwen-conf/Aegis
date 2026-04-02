package observability

import (
	"log/slog"
	"os"
)

type Logger struct {
	inner *slog.Logger
}

func NewLogger() *Logger {
	return &Logger{
		inner: slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		})),
	}
}

func (l *Logger) Info(msg string, args ...any) {
	l.inner.Info(msg, args...)
}

func (l *Logger) Error(msg string, args ...any) {
	l.inner.Error(msg, args...)
}
