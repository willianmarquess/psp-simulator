package httpserver

import (
	"context"
	"errors"
	"github.com/gofiber/contrib/v3/prometheus"
	"github.com/gofiber/contrib/v3/swaggerui"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/recover"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
	"log/slog"
	"net/http"
	"time"
)

type ReadinessCheck func(context.Context) error
type Config struct {
	ServiceName      string
	Addr             string
	ShutdownTimeout  time.Duration
	ReadinessTimeout time.Duration
	Spec             []byte
	Logger           *slog.Logger
	CheckReadiness   ReadinessCheck
	CobCreator       CobCreator
	CobGenerator     CobGenerator
	CobReader        CobReader
	CobReviser       CobReviser
	CobLister        CobLister
	CobValidator     CobRequestValidator
}
type Server struct {
	app              *fiber.App
	addr             string
	shutdownTimeout  time.Duration
	readinessTimeout time.Duration
	checkReadiness   ReadinessCheck
}
type healthResponse struct {
	Status         string `json:"status"`
	Service        string `json:"service"`
	PixSpecVersion string `json:"pix_spec_version"`
}
type problem struct {
	Type     string `json:"type"`
	Title    string `json:"title"`
	Status   int    `json:"status"`
	Detail   string `json:"detail,omitempty"`
	Instance string `json:"instance,omitempty"`
}
type apiError struct {
	status int
	typeID string
	title  string
	detail string
}

func (e *apiError) Error() string {
	return e.detail
}

func newAPIError(status int, typeID, title, detail string) error {
	return &apiError{status: status, typeID: typeID, title: title, detail: detail}
}

func New(cfg Config) *Server {
	server := &Server{addr: cfg.Addr, shutdownTimeout: cfg.ShutdownTimeout, readinessTimeout: cfg.ReadinessTimeout, checkReadiness: cfg.CheckReadiness}
	errorHandler := server.errorHandler(cfg.Logger)
	server.app = fiber.New(fiber.Config{AppName: cfg.ServiceName, ReadTimeout: 5 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: 60 * time.Second, ErrorHandler: errorHandler})
	server.app.Use(requestLogger(cfg.Logger, errorHandler))
	server.app.Use(prometheus.New(prometheus.Config{ServiceName: cfg.ServiceName, MetricsPath: "/metrics", SkipURIs: []string{"/healthz", "/readyz"}}))
	server.app.Use(recover.New())
	server.app.Get("/healthz", server.health(cfg.ServiceName))
	server.app.Get("/readyz", server.readiness)
	server.app.Get("/openapi/pix.yaml", func(c fiber.Ctx) error {
		c.Set(fiber.HeaderContentType, "application/yaml")
		return c.Send(cfg.Spec)
	})
	if cfg.CobCreator != nil && cfg.CobGenerator != nil && cfg.CobReader != nil && cfg.CobReviser != nil && cfg.CobLister != nil && cfg.CobValidator != nil {
		registerCobRoutes(server.app, cfg.CobCreator, cfg.CobGenerator, cfg.CobReader, cfg.CobReviser, cfg.CobLister, cfg.CobValidator)
	}
	server.app.Use(swaggerui.New(swaggerui.Config{BasePath: "/", Path: "docs", Title: "PSP Simulator - Pix API", FileContent: cfg.Spec}))
	return server
}
func (s *Server) Listen(ctx context.Context) error {
	return s.app.Listen(s.addr, fiber.ListenConfig{GracefulContext: ctx, ShutdownTimeout: s.shutdownTimeout})
}
func (s *Server) health(serviceName string) fiber.Handler {
	response := healthResponse{Status: "ok", Service: serviceName, PixSpecVersion: pixspec.Version}
	return func(c fiber.Ctx) error {
		return c.JSON(response)
	}
}
func (s *Server) readiness(c fiber.Ctx) error {
	ctx, cancel := context.WithTimeout(context.Background(), s.readinessTimeout)
	defer cancel()
	if err := s.checkReadiness(ctx); err != nil {
		return fiber.NewError(fiber.StatusServiceUnavailable, "service is not ready")
	}
	return c.JSON(fiber.Map{"status": "ready"})
}
func (s *Server) errorHandler(logger *slog.Logger) fiber.ErrorHandler {
	return func(c fiber.Ctx, err error) error {
		status := fiber.StatusInternalServerError
		typeID := "about:blank"
		title := http.StatusText(status)
		detail := "request could not be completed"
		var apiErr *apiError
		if errors.As(err, &apiErr) {
			status = apiErr.status
			typeID = "https://pix.bcb.gov.br/api/v2/error/" + apiErr.typeID
			title = apiErr.title
			detail = apiErr.detail
		}
		var fiberErr *fiber.Error
		if apiErr == nil && errors.As(err, &fiberErr) {
			status = fiberErr.Code
			title = http.StatusText(status)
		}
		logger.ErrorContext(context.Background(), "request failed", "method", c.Method(), "path", c.Path(), "status", status, "error", err)
		c.Set(fiber.HeaderContentType, "application/problem+json")
		return c.Status(status).JSON(problem{Type: typeID, Title: title, Status: status, Detail: detail, Instance: c.Path()})
	}
}
func requestLogger(logger *slog.Logger, errorHandler fiber.ErrorHandler) fiber.Handler {
	return func(c fiber.Ctx) error {
		started := time.Now()
		err := c.Next()
		if err != nil {
			err = errorHandler(c, err)
		}
		logger.InfoContext(context.Background(), "request completed", "method", c.Method(), "route", c.Route().Path, "status", c.Response().StatusCode(), "duration_ms", time.Since(started).Milliseconds())
		return err
	}
}
