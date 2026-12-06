package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	clearConfigEnvironment(t)
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.ServiceName != "psp-simulator" {
		t.Errorf("ServiceName = %q, want %q", cfg.ServiceName, "psp-simulator")
	}
	if cfg.HTTP.Addr != ":8080" {
		t.Errorf("HTTP.Addr = %q, want %q", cfg.HTTP.Addr, ":8080")
	}
	if cfg.Database.MaxConns != 20 || cfg.Database.MinConns != 2 {
		t.Errorf("pool size = (%d, %d), want (20, 2)", cfg.Database.MaxConns, cfg.Database.MinConns)
	}
	if cfg.Log.Level != slog.LevelInfo {
		t.Errorf("Log.Level = %v, want %v", cfg.Log.Level, slog.LevelInfo)
	}
}
func TestLoadOverrides(t *testing.T) {
	clearConfigEnvironment(t)
	t.Setenv("PSP_HTTP_ADDR", ":9090")
	t.Setenv("PSP_DATABASE_MAX_CONNS", "40")
	t.Setenv("PSP_DATABASE_MIN_CONNS", "4")
	t.Setenv("PSP_SHUTDOWN_TIMEOUT", "15s")
	t.Setenv("PSP_LOG_LEVEL", "debug")
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.HTTP.Addr != ":9090" || cfg.HTTP.ShutdownTimeout != 15*time.Second {
		t.Errorf("HTTP config = %+v", cfg.HTTP)
	}
	if cfg.Database.MaxConns != 40 || cfg.Database.MinConns != 4 {
		t.Errorf("Database config = %+v", cfg.Database)
	}
	if cfg.Log.Level != slog.LevelDebug {
		t.Errorf("Log.Level = %v, want %v", cfg.Log.Level, slog.LevelDebug)
	}
}
func TestLoadRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name    string
		key     string
		value   string
		wantErr string
	}{{name: "duration", key: "PSP_SHUTDOWN_TIMEOUT", value: "soon", wantErr: "parse PSP_SHUTDOWN_TIMEOUT"}, {name: "non-positive duration", key: "PSP_READINESS_TIMEOUT", value: "0s", wantErr: "must be positive"}, {name: "max connections", key: "PSP_DATABASE_MAX_CONNS", value: "0", wantErr: "must be positive"}, {name: "minimum exceeds maximum", key: "PSP_DATABASE_MIN_CONNS", value: "21", wantErr: "must not exceed"}, {name: "log level", key: "PSP_LOG_LEVEL", value: "verbose", wantErr: "parse PSP_LOG_LEVEL"}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearConfigEnvironment(t)
			t.Setenv(tt.key, tt.value)
			_, err := Load()
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Load() error = %v, want containing %q", err, tt.wantErr)
			}
		})
	}
}
func clearConfigEnvironment(t *testing.T) {
	t.Helper()
	t.Setenv("PSP_CLIENTS", "")
	t.Setenv("PSP_PUBLIC_URL", "http://localhost:8080")
	t.Setenv("PSP_WEBHOOK_ALLOWED_HOSTS", "")
	t.Setenv("PSP_WEBHOOK_ALLOW_HTTP", "false")
	for _, key := range []string{"PSP_SERVICE_NAME", "PSP_ENVIRONMENT", "PSP_HTTP_ADDR", "PSP_DATABASE_URL", "PSP_DATABASE_MAX_CONNS", "PSP_DATABASE_MIN_CONNS", "PSP_DATABASE_CONNECT_TIMEOUT", "PSP_SHUTDOWN_TIMEOUT", "PSP_READINESS_TIMEOUT", "PSP_LOG_LEVEL", "PSP_SPEC_PATH", "PSP_MIGRATIONS_PATH"} {
		t.Setenv(key, "")
	}
	t.Setenv("PSP_SERVICE_NAME", defaultServiceName)
	t.Setenv("PSP_ENVIRONMENT", defaultEnvironment)
	t.Setenv("PSP_HTTP_ADDR", defaultHTTPAddr)
	t.Setenv("PSP_DATABASE_URL", defaultDatabaseURL)
	t.Setenv("PSP_DATABASE_MAX_CONNS", "20")
	t.Setenv("PSP_DATABASE_MIN_CONNS", "2")
	t.Setenv("PSP_DATABASE_CONNECT_TIMEOUT", "5s")
	t.Setenv("PSP_SHUTDOWN_TIMEOUT", "10s")
	t.Setenv("PSP_READINESS_TIMEOUT", "2s")
	t.Setenv("PSP_LOG_LEVEL", "info")
	t.Setenv("PSP_SPEC_PATH", defaultSpecPath)
	t.Setenv("PSP_MIGRATIONS_PATH", "internal/postgres/migrations")
}
