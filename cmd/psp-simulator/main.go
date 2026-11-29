package main

import (
	"context"
	"fmt"
	"github.com/willianmarquess/psp-simulator/internal/app"
	"github.com/willianmarquess/psp-simulator/internal/config"
	"github.com/willianmarquess/psp-simulator/internal/telemetry"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application stopped", "error", err)
		os.Exit(1)
	}
}
func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load configuration: %w", err)
	}
	logger := telemetry.NewLogger(cfg.Log.Level, cfg.Environment)
	slog.SetDefault(logger)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return app.Run(ctx, cfg, logger)
}
