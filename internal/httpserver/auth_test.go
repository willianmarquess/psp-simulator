package httpserver

import (
	"context"
	"io"
	"log/slog"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/willianmarquess/psp-simulator/internal/identity"
)

func TestManagementAuthentication(t *testing.T) {
	creator := &cobCreatorStub{}
	server := New(Config{ServiceName: "auth-test", Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), ShutdownTimeout: time.Second, ReadinessTimeout: time.Second, CheckReadiness: func(context.Context) error { return nil }, CobCreator: creator, CobGenerator: creator, CobReader: creator, CobReviser: creator, CobLister: creator, CobValidator: cobValidatorStub{}, Clients: []identity.Client{{Receiver: "read-only", Token: "read-only-test-token", Scopes: []string{"cob.read"}}}})
	for _, tt := range []struct {
		method, path, token string
		status              int
	}{
		{"GET", "/cob/TXID1234567890123456789012", "", 401},
		{"GET", "/cob/TXID1234567890123456789012", "invalid", 401},
		{"POST", "/cob", "read-only-test-token", 403},
		{"GET", "/cob/TXID1234567890123456789012", "read-only-test-token", 200},
	} {
		req := httptest.NewRequest(tt.method, tt.path, nil)
		if tt.token != "" {
			req.Header.Set("Authorization", "Bearer "+tt.token)
		}
		res, err := server.app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != tt.status {
			t.Errorf("%s %s status=%d,want %d", tt.method, tt.path, res.StatusCode, tt.status)
		}
		if tt.status >= 400 && res.Header.Get("Content-Type") != "application/problem+json" {
			t.Errorf("error content type=%q, want application/problem+json", res.Header.Get("Content-Type"))
		}
		if err := res.Body.Close(); err != nil {
			t.Error(err)
		}
	}
}
