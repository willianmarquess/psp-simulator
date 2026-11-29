package config

import (
	"fmt"
	"log/slog"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultServiceName      = "psp-simulator"
	defaultEnvironment      = "development"
	defaultHTTPAddr         = ":8080"
	defaultDatabaseURL      = "postgres://postgres:postgres@localhost:5432/psp_simulator?sslmode=disable"
	defaultSpecPath         = "api/openapi/bacen/pix-2.10.0.yaml"
	defaultShutdownTimeout  = 10 * time.Second
	defaultReadinessTimeout = 2 * time.Second
	defaultConnectTimeout   = 5 * time.Second
	defaultMaxConns         = int32(20)
	defaultMinConns         = int32(2)
)

type Config struct {
	ServiceName string
	Environment string
	HTTP        HTTP
	Database    Database
	Migrations  Migrations
	Log         Log
}
type HTTP struct {
	Addr             string
	SpecPath         string
	ShutdownTimeout  time.Duration
	ReadinessTimeout time.Duration
}
type Database struct {
	URL            string
	MaxConns       int32
	MinConns       int32
	ConnectTimeout time.Duration
}
type Migrations struct{ Path string }
type Log struct{ Level slog.Level }

func Load() (Config, error) {
	shutdownTimeout, err := duration("PSP_SHUTDOWN_TIMEOUT", defaultShutdownTimeout)
	if err != nil {
		return Config{}, err
	}
	readinessTimeout, err := duration("PSP_READINESS_TIMEOUT", defaultReadinessTimeout)
	if err != nil {
		return Config{}, err
	}
	connectTimeout, err := duration("PSP_DATABASE_CONNECT_TIMEOUT", defaultConnectTimeout)
	if err != nil {
		return Config{}, err
	}
	maxConns, err := positiveInt32("PSP_DATABASE_MAX_CONNS", defaultMaxConns)
	if err != nil {
		return Config{}, err
	}
	minConns, err := nonNegativeInt32("PSP_DATABASE_MIN_CONNS", defaultMinConns)
	if err != nil {
		return Config{}, err
	}
	if minConns > maxConns {
		return Config{}, fmt.Errorf("PSP_DATABASE_MIN_CONNS must not exceed PSP_DATABASE_MAX_CONNS")
	}
	var level slog.Level
	if err := level.UnmarshalText([]byte(env("PSP_LOG_LEVEL", "info"))); err != nil {
		return Config{}, fmt.Errorf("parse PSP_LOG_LEVEL: %w", err)
	}
	cfg := Config{ServiceName: env("PSP_SERVICE_NAME", defaultServiceName), Environment: env("PSP_ENVIRONMENT", defaultEnvironment), HTTP: HTTP{Addr: env("PSP_HTTP_ADDR", defaultHTTPAddr), SpecPath: env("PSP_SPEC_PATH", defaultSpecPath), ShutdownTimeout: shutdownTimeout, ReadinessTimeout: readinessTimeout}, Database: Database{URL: env("PSP_DATABASE_URL", defaultDatabaseURL), MaxConns: maxConns, MinConns: minConns, ConnectTimeout: connectTimeout}, Migrations: Migrations{Path: env("PSP_MIGRATIONS_PATH", "internal/postgres/migrations")}, Log: Log{Level: level}}
	if strings.TrimSpace(cfg.ServiceName) == "" {
		return Config{}, fmt.Errorf("PSP_SERVICE_NAME must not be empty")
	}
	if strings.TrimSpace(cfg.HTTP.Addr) == "" {
		return Config{}, fmt.Errorf("PSP_HTTP_ADDR must not be empty")
	}
	if strings.TrimSpace(cfg.Database.URL) == "" {
		return Config{}, fmt.Errorf("PSP_DATABASE_URL must not be empty")
	}
	return cfg, nil
}
func env(name, fallback string) string {
	if value, ok := os.LookupEnv(name); ok {
		return value
	}
	return fallback
}
func duration(name string, fallback time.Duration) (time.Duration, error) {
	value := env(name, fallback.String())
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", name, err)
	}
	if parsed <= 0 {
		return 0, fmt.Errorf("%s must be positive", name)
	}
	return parsed, nil
}
func positiveInt32(name string, fallback int32) (int32, error) {
	value, err := int32Value(name, fallback)
	if err != nil {
		return 0, err
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s must be positive", name)
	}
	return value, nil
}
func nonNegativeInt32(name string, fallback int32) (int32, error) {
	value, err := int32Value(name, fallback)
	if err != nil {
		return 0, err
	}
	if value < 0 {
		return 0, fmt.Errorf("%s must not be negative", name)
	}
	return value, nil
}
func int32Value(name string, fallback int32) (int32, error) {
	value := env(name, strconv.FormatInt(int64(fallback), 10))
	parsed, err := strconv.ParseInt(value, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", name, err)
	}
	return int32(parsed), nil
}
