package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/willianmarquess/psp-simulator/internal/cob"
	"github.com/willianmarquess/psp-simulator/internal/identity"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

type cobCreatorStub struct {
	err error
}

func authorizedRequest(method, target string, body io.Reader) *http.Request {
	request := httptest.NewRequest(method, target, body)
	request.Header.Set("Authorization", "Bearer simulator-dev-token")
	return request
}

type cobValidatorStub struct{}

func (cobValidatorStub) ValidateCobCreate(body []byte) (pixspec.CobSolicitada, error) {
	var request pixspec.CobSolicitada
	if err := json.Unmarshal(body, &request); err != nil {
		return pixspec.CobSolicitada{}, err
	}
	return request, nil
}

func (cobValidatorStub) ValidateCobGenerate(body []byte) (pixspec.CobSolicitada, error) {
	return cobValidatorStub{}.ValidateCobCreate(body)
}

func (cobValidatorStub) ValidateCobRevise(body []byte) (pixspec.CobRevisada, error) {
	var request pixspec.CobRevisada
	if err := json.Unmarshal(body, &request); err != nil {
		return pixspec.CobRevisada{}, err
	}
	return request, nil
}

func (s *cobCreatorStub) Create(_ context.Context, txID string, request pixspec.CobSolicitada) (pixspec.CobGerada, error) {
	if s.err != nil {
		return pixspec.CobGerada{}, s.err
	}
	response := pixspec.CobGerada{Chave: request.Chave, Txid: txID, Status: pixspec.CobStatusATIVA}
	response.Calendario.Criacao = time.Date(2026, time.November, 29, 12, 30, 0, 0, time.UTC)
	response.Calendario.Expiracao = 86400
	response.Valor.Original = request.Valor.Original
	return response, nil
}

func (s *cobCreatorStub) CreateGenerated(ctx context.Context, request pixspec.CobSolicitada) (pixspec.CobGerada, error) {
	return s.Create(ctx, "GENERATEDTXID12345678901234567", request)
}

func (s *cobCreatorStub) Get(_ context.Context, txID string, revision *pixspec.Revisao) (pixspec.CobCompleta, error) {
	if s.err != nil {
		return pixspec.CobCompleta{}, s.err
	}
	response := pixspec.CobCompleta{Status: pixspec.CobStatusATIVA}
	response.Txid = &txID
	response.Revisao = revision
	if response.Revisao == nil {
		current := int32(0)
		response.Revisao = &current
	}
	return response, nil
}

func (s *cobCreatorStub) Revise(_ context.Context, txID string, request pixspec.CobRevisada) (pixspec.CobGerada, error) {
	if s.err != nil {
		return pixspec.CobGerada{}, s.err
	}
	response := pixspec.CobGerada{Txid: txID, Status: pixspec.CobStatusATIVA}
	revision := pixspec.Revisao(1)
	response.Revisao = &revision
	if request.Valor != nil && request.Valor.Original != nil {
		response.Valor.Original = *request.Valor.Original
	}
	return response, nil
}

func (s *cobCreatorStub) List(_ context.Context, filter cob.ListFilter) (pixspec.CobsConsultadas, error) {
	if s.err != nil {
		return pixspec.CobsConsultadas{}, s.err
	}
	payload := struct {
		Cobs       []any                         `json:"cobs"`
		Parametros pixspec.ParametrosConsultaCob `json:"parametros"`
	}{
		Cobs: make([]any, 0),
		Parametros: pixspec.ParametrosConsultaCob{
			Inicio: filter.Start,
			Fim:    filter.End,
			Paginacao: pixspec.Paginacao{
				PaginaAtual:            int(filter.Page),
				ItensPorPagina:         int(filter.PageSize),
				QuantidadeDePaginas:    1,
				QuantidadeTotalDeItens: 0,
			},
		},
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return pixspec.CobsConsultadas{}, err
	}
	var response pixspec.CobsConsultadas
	if err := json.Unmarshal(encoded, &response); err != nil {
		return pixspec.CobsConsultadas{}, err
	}
	return response, nil
}

func TestOperationalEndpoints(t *testing.T) {
	ready := true
	creator := &cobCreatorStub{}
	server := New(Config{
		Clients:          []identity.Client{{Receiver: "default", Token: "simulator-dev-token", Scopes: []string{"cob.read", "cob.write"}}},
		ServiceName:      "test-service",
		Addr:             ":0",
		ShutdownTimeout:  time.Second,
		ReadinessTimeout: time.Second,
		Spec:             []byte("openapi: 3.0.0\n"),
		Logger:           slog.New(slog.NewTextHandler(io.Discard, nil)),
		CheckReadiness: func(context.Context) error {
			if ready {
				return nil
			}
			return errors.New("database unavailable")
		},
		CobCreator:   creator,
		CobGenerator: creator,
		CobReader:    creator,
		CobReviser:   creator,
		CobLister:    creator,
		CobValidator: cobValidatorStub{},
	})

	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
	}{
		{name: "liveness", path: "/healthz", wantStatus: 200, wantBody: `"pix_spec_version":"2.10.0"`},
		{name: "readiness", path: "/readyz", wantStatus: 200, wantBody: `"status":"ready"`},
		{name: "OpenAPI", path: "/openapi/pix.yaml", wantStatus: 200, wantBody: "openapi: 3.0.0"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := server.app.Test(authorizedRequest("GET", tt.path, nil))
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
	response, err := server.app.Test(authorizedRequest("GET", "/readyz", nil))
	if err != nil {
		t.Fatalf("Test() error = %v", err)
	}
	defer response.Body.Close()
	if response.StatusCode != 503 {
		t.Errorf("readiness status = %d, want 503", response.StatusCode)
	}

	t.Run("create cob", func(t *testing.T) {
		body := `{"calendario":{},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":{"original":"10.00"}}`
		request := authorizedRequest("PUT", "/cob/TXID1234567890123456789012", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		var generated pixspec.CobGerada
		if err := json.NewDecoder(response.Body).Decode(&generated); err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		if response.StatusCode != 201 || generated.Txid != "TXID1234567890123456789012" {
			t.Errorf("PUT /cob response = (%d, %q), want (201, %q)", response.StatusCode, generated.Txid, "TXID1234567890123456789012")
		}
	})

	t.Run("create cob with generated txid", func(t *testing.T) {
		body := `{"calendario":{},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":{"original":"10.00"}}`
		request := authorizedRequest("POST", "/cob", strings.NewReader(body))
		request.Header.Set("Content-Type", "application/json")
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		var generated pixspec.CobGerada
		if err := json.NewDecoder(response.Body).Decode(&generated); err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		if response.StatusCode != 201 || generated.Txid != "GENERATEDTXID12345678901234567" {
			t.Errorf("POST /cob response = (%d, %q), want (201, %q)", response.StatusCode, generated.Txid, "GENERATEDTXID12345678901234567")
		}
	})

	t.Run("invalid generated cob", func(t *testing.T) {
		request := authorizedRequest("POST", "/cob", strings.NewReader(`{"valor":`))
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatalf("ReadAll() error = %v", err)
		}
		if response.StatusCode != 400 || !strings.Contains(string(body), "CobOperacaoInvalida") {
			t.Errorf("POST /cob invalid response = (%d, %q), want 400 problem", response.StatusCode, body)
		}
	})

	t.Run("generated cob unavailable", func(t *testing.T) {
		creator.err = cob.ErrUnavailable
		t.Cleanup(func() { creator.err = nil })
		body := `{"calendario":{},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":{"original":"10.00"}}`
		request := authorizedRequest("POST", "/cob", strings.NewReader(body))
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		if response.StatusCode != 503 {
			t.Errorf("POST /cob unavailable status = %d, want 503", response.StatusCode)
		}
	})

	t.Run("invalid cob", func(t *testing.T) {
		creator.err = cob.ErrInvalid
		request := authorizedRequest("PUT", "/cob/invalid", strings.NewReader(`{"calendario":{},"chave":"key","valor":{"original":"10.00"}}`))
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatalf("ReadAll() error = %v", err)
		}
		if response.StatusCode != 400 || !strings.Contains(string(body), "CobOperacaoInvalida") {
			t.Errorf("PUT /cob invalid response = (%d, %q), want 400 problem", response.StatusCode, body)
		}
	})

	t.Run("get cob", func(t *testing.T) {
		creator.err = nil
		request := authorizedRequest("GET", "/cob/TXID1234567890123456789012?revisao=0", nil)
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		var complete pixspec.CobCompleta
		if err := json.NewDecoder(response.Body).Decode(&complete); err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		if response.StatusCode != 200 || complete.Txid == nil || *complete.Txid != "TXID1234567890123456789012" {
			t.Errorf("GET /cob response = (%d, %v), want (200, %q)", response.StatusCode, complete.Txid, "TXID1234567890123456789012")
		}
	})

	t.Run("invalid cob revision", func(t *testing.T) {
		request := authorizedRequest("GET", "/cob/TXID1234567890123456789012?revisao=invalid", nil)
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatalf("ReadAll() error = %v", err)
		}
		if response.StatusCode != 400 || !strings.Contains(string(body), "CobConsultaInvalida") {
			t.Errorf("GET /cob invalid revision response = (%d, %q), want 400 problem", response.StatusCode, body)
		}
	})

	t.Run("cob not found", func(t *testing.T) {
		creator.err = cob.ErrNotFound
		request := authorizedRequest("GET", "/cob/TXID1234567890123456789012", nil)
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatalf("ReadAll() error = %v", err)
		}
		if response.StatusCode != 404 || !strings.Contains(string(body), "CobNaoEncontrado") {
			t.Errorf("GET /cob missing response = (%d, %q), want 404 problem", response.StatusCode, body)
		}
	})

	t.Run("revise cob", func(t *testing.T) {
		creator.err = nil
		request := authorizedRequest("PATCH", "/cob/TXID1234567890123456789012", strings.NewReader(`{"valor":{"original":"20.00"}}`))
		request.Header.Set("Content-Type", "application/json")
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		var revised pixspec.CobGerada
		if err := json.NewDecoder(response.Body).Decode(&revised); err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		if response.StatusCode != 200 || revised.Revisao == nil || *revised.Revisao != 1 {
			t.Errorf("PATCH /cob response = (%d, %v), want (200, 1)", response.StatusCode, revised.Revisao)
		}
	})

	t.Run("invalid cob revision body", func(t *testing.T) {
		request := authorizedRequest("PATCH", "/cob/TXID1234567890123456789012", strings.NewReader(`{"valor":`))
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatalf("ReadAll() error = %v", err)
		}
		if response.StatusCode != 400 || !strings.Contains(string(body), "CobOperacaoInvalida") {
			t.Errorf("PATCH /cob invalid response = (%d, %q), want 400 problem", response.StatusCode, body)
		}
	})

	t.Run("revise missing cob", func(t *testing.T) {
		creator.err = cob.ErrNotFound
		request := authorizedRequest("PATCH", "/cob/TXID1234567890123456789012", strings.NewReader(`{"valor":{"original":"20.00"}}`))
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatalf("ReadAll() error = %v", err)
		}
		if response.StatusCode != 404 || !strings.Contains(string(body), "CobNaoEncontrado") {
			t.Errorf("PATCH /cob missing response = (%d, %q), want 404 problem", response.StatusCode, body)
		}
	})

	t.Run("list cobs", func(t *testing.T) {
		creator.err = nil
		request := authorizedRequest("GET", "/cob?inicio=2026-11-29T00:00:00Z&fim=2026-11-30T00:00:00Z", nil)
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		var listed pixspec.CobsConsultadas
		if err := json.NewDecoder(response.Body).Decode(&listed); err != nil {
			t.Fatalf("Decode() error = %v", err)
		}
		if response.StatusCode != 200 || listed.Parametros.Paginacao.ItensPorPagina != 100 {
			t.Errorf("GET /cob response = (%d, %+v), want (200, page size 100)", response.StatusCode, listed.Parametros.Paginacao)
		}
	})

	t.Run("list cobs without period", func(t *testing.T) {
		request := authorizedRequest("GET", "/cob", nil)
		response, err := server.app.Test(request)
		if err != nil {
			t.Fatalf("Test() error = %v", err)
		}
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		if err != nil {
			t.Fatalf("ReadAll() error = %v", err)
		}
		if response.StatusCode != 400 || !strings.Contains(string(body), "CobConsultaInvalida") {
			t.Errorf("GET /cob invalid response = (%d, %q), want 400 problem", response.StatusCode, body)
		}
	})
}
