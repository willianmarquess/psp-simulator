package app

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/willianmarquess/psp-simulator/internal/cob"
	"github.com/willianmarquess/psp-simulator/internal/config"
	"github.com/willianmarquess/psp-simulator/internal/httpserver"
	"github.com/willianmarquess/psp-simulator/internal/pix"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
	"github.com/willianmarquess/psp-simulator/internal/postgres"
	"github.com/willianmarquess/psp-simulator/internal/qrcode"
	"github.com/willianmarquess/psp-simulator/internal/simulator"
)

func Run(ctx context.Context, cfg config.Config, logger *slog.Logger) error {
	spec, err := pixspec.Load(cfg.HTTP.SpecPath)
	if err != nil {
		return err
	}
	validator, err := pixspec.NewValidator(spec)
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
	cobRepository := postgres.NewCobRepository(pool, cfg.PublicURL)
	cobService := cob.NewService(cobRepository, time.Now)
	signer, err := qrcode.NewTestSigner(cfg.PublicURL)
	if err != nil {
		return err
	}
	pixService := pix.NewService(postgres.NewPixRepository(pool), time.Now)
	simulationStore := postgres.NewSimulatorRepository(pool)
	worker := simulator.Worker{Kinds: []string{"PAY", "REFUND", "SPONTANEOUS"}, Store: simulationStore, Payments: pixService, Clients: cfg.Clients, Policy: cfg.WebhookPolicy, Logger: logger}
	callbackWorker := simulator.Worker{Kinds: []string{"WEBHOOK"}, Store: simulationStore, Policy: cfg.WebhookPolicy, Logger: logger}
	workerCtx, stopWorker := context.WithCancel(ctx)
	var workers sync.WaitGroup
	workers.Go(func() { worker.Run(workerCtx) })
	workers.Go(func() { callbackWorker.Run(workerCtx) })
	defer func() { stopWorker(); workers.Wait() }()
	server := httpserver.New(httpserver.Config{SimulationStore: simulationStore, WebhookPolicy: cfg.WebhookPolicy, PixService: pixService, PayloadReader: cobRepository, QRSigner: signer, Clients: cfg.Clients, ServiceName: cfg.ServiceName, Addr: cfg.HTTP.Addr, ShutdownTimeout: cfg.HTTP.ShutdownTimeout, ReadinessTimeout: cfg.HTTP.ReadinessTimeout, Spec: spec, Logger: logger, CheckReadiness: pool.Ping, CobCreator: cobService, CobGenerator: cobService, CobReader: cobService, CobReviser: cobService, CobLister: cobService, CobValidator: validator})
	logger.InfoContext(ctx, "starting HTTP server", "address", cfg.HTTP.Addr, "pix_spec_version", pixspec.Version)
	if err := server.Listen(ctx); err != nil {
		return fmt.Errorf("serve HTTP: %w", err)
	}
	logger.Info("HTTP server stopped")
	return nil
}
