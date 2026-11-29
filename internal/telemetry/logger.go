package telemetry

import (
	"log/slog"
	"os"
)

func NewLogger(level slog.Level, environment string) *slog.Logger {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})
	return slog.New(handler).With("environment", environment)
}
