package httpserver

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOperationalEndpoints(t *testing.T) {
	ready := true
	server := New(Config{ServiceName: "test-service", Addr: ":0", ShutdownTimeout: time.Second, ReadinessTimeout: time.Second, Spec: []byte("openapi: 3.0.0\n"), Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), CheckReadiness: func(context.Context) error {
		if ready {
			return nil
		}
		return errors.New("database unavailable")
	}})
	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
	}{{name: "liveness", path: "/healthz", wantStatus: 200, wantBody: `"pix_spec_version":"2.10.0"`}, {name: "readiness", path: "/readyz", wantStatus: 200, wantBody: `"status":"ready"`}, {name: "OpenAPI", path: "/openapi/pix.yaml", wantStatus: 200, wantBody: "openapi: 3.0.0"}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := server.app.Test(httptest.NewRequest("GET", tt.path, nil))
			if err != nil {
				t.Fatalf("Test() error = %v", err)
			}
			defer response.Body.Close()
			body, err := io.ReadAll(response.Body)
			if err != nil {
				t.Fatalf("ReadAll() error = %v", err)
			}
			if response.StatusCode != tt.wantStatus || !strings.Contains(string(body), tt.wantBody) {
				t.Errorf("response = (%d, %q), want (%d, containing %q)", response.StatusCode, body, tt.wantStatus, tt.wantBody)
			}
		})
	}
	ready = false
	response, err := server.app.Test(httptest.NewRequest("GET", "/readyz", nil))
	if err != nil {
		t.Fatalf("Test() error = %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != 503 {
		t.Errorf("readiness status = %d, want 503", response.StatusCode)
	}
}
