package app

import (
	"context"
	"fmt"
	"github.com/willianmarquess/psp-simulator/internal/config"
	"github.com/willianmarquess/psp-simulator/internal/httpserver"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
	"github.com/willianmarquess/psp-simulator/internal/postgres"
	"log/slog"
)

func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	spec, err := pixspec.Load(cfg.HTTP.SpecPath)
	if err != nil {
		return err
	}
	pool, err := postgres.Open(ctx, cfg.Database)
	if err != nil {
		return err
	}
	defer pool.Close()
	if err := postgres.Migrate(ctx, pool, cfg.Migrations.Path); err != nil {
		return err
	}
	server := httpserver.New(httpserver.Config{ServiceName: cfg.ServiceName, Addr: cfg.HTTP.Addr, ShutdownTimeout: cfg.HTTP.ShutdownTimeout, ReadinessTimeout: cfg.HTTP.ReadinessTimeout, Spec: spec, Logger: logger, CheckReadiness: pool.Ping})
	logger.InfoContext(ctx, "starting HTTP server", "address", cfg.HTTP.Addr, "pix_spec_version", pixspec.Version)
	if err := server.Listen(ctx); err != nil {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	logger.Info("HTTP server stopped")
	return nil
}
