package integration_test

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

type client struct {
	baseURL string
	http    *http.Client
	token   string
}

type response struct {
	status int
	body   []byte
}

type cobResponse struct {
	TxID     string `json:"txid"`
	Revision int    `json:"revisao"`
	Status   string `json:"status"`
	Calendar struct {
		Creation   time.Time `json:"criacao"`
		Expiration int       `json:"expiracao"`
	} `json:"calendario"`
	Debtor struct {
		CPF  string `json:"cpf"`
		Name string `json:"nome"`
	} `json:"devedor"`
	Amount struct {
		Original string `json:"original"`
	} `json:"valor"`
	Location *struct {
		ID   int64  `json:"id"`
		Type string `json:"tipoCob"`
	} `json:"loc,omitempty"`
}

type listResponse struct {
	Cobs       []cobResponse `json:"cobs"`
	Parameters struct {
		Pagination struct {
			CurrentPage int `json:"paginaAtual"`
			PageSize    int `json:"itensPorPagina"`
			PageCount   int `json:"quantidadeDePaginas"`
			Total       int `json:"quantidadeTotalDeItens"`
		} `json:"paginacao"`
	} `json:"parametros"`
}

func TestCobAPIIntegration(t *testing.T) {
	baseURL := os.Getenv("PSP_INTEGRATION_BASE_URL")
	if baseURL == "" {
		if os.Getenv("PSP_INTEGRATION_REQUIRED") == "true" {
			t.Fatal("PSP_INTEGRATION_BASE_URL required")
		}
		t.Skip("PSP_INTEGRATION_BASE_URL is not set")
	}
	api := client{baseURL: strings.TrimRight(baseURL, "/"), http: &http.Client{Timeout: 5 * time.Second}}
	txID := randomTxID(t)
	businessTxID := randomTxID(t)
	missingTxID := randomTxID(t)
	cpf := randomDigits(t, 11)
	cnpj := randomDigits(t, 14)
	generatedBody := []byte(`{"calendario":{},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":{"original":"10.00"}}`)
	requestBody := fmt.Appendf(nil, `{"calendario":{},"devedor":{"cpf":"%s","nome":"Integration Test"},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":{"original":"10.00"}}`, cpf)
	changedBody := fmt.Appendf(nil, `{"calendario":{},"devedor":{"cpf":"%s","nome":"Integration Test"},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":{"original":"11.00"}}`, cpf)
	businessBody := fmt.Appendf(nil, `{"calendario":{},"devedor":{"cnpj":"%s","nome":"Integration Business"},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":{"original":"15.00"}}`, cnpj)
	start := time.Now().UTC().Add(-5 * time.Minute).Format(time.RFC3339)
	end := time.Now().UTC().Add(5 * time.Minute).Format(time.RFC3339)

	t.Run("operational endpoints", func(t *testing.T) {
		assertStatusContains(t, api.do(t, http.MethodGet, "/healthz", nil), http.StatusOK, `"pix_spec_version":"2.10.0"`)
		assertStatusContains(t, api.do(t, http.MethodGet, "/readyz", nil), http.StatusOK, `"status":"ready"`)
		assertStatusContains(t, api.do(t, http.MethodGet, "/openapi/pix.yaml", nil), http.StatusOK, "openapi:")
	})

	t.Run("generated txid", func(t *testing.T) {
		got := decodeCob(t, api.do(t, http.MethodPost, "/cob", generatedBody), http.StatusCreated)
		if len(got.TxID) != 32 {
			t.Errorf("POST /cob txid length = %d, want 32", len(got.TxID))
		}
		assertStatusContains(t, api.do(t, http.MethodPost, "/cob", []byte(`{"valor":`)), http.StatusBadRequest, "CobOperacaoInvalida")
	})

	var created cobResponse
	t.Run("create", func(t *testing.T) {
		created = decodeCob(t, api.do(t, http.MethodPut, "/cob/"+txID, requestBody), http.StatusCreated)
		if created.TxID != txID || created.Revision != 0 || created.Status != "ATIVA" || created.Amount.Original != "10.00" || created.Calendar.Expiration != 86400 {
			t.Errorf("PUT /cob/%s response = %+v, want active revision 0 with amount 10.00 and expiration 86400", txID, created)
		}
		assertStatusContains(t, api.do(t, http.MethodPut, "/cob/short", requestBody), http.StatusBadRequest, "CobOperacaoInvalida")
		business := decodeCob(t, api.do(t, http.MethodPut, "/cob/"+businessTxID, businessBody), http.StatusCreated)
		if business.TxID != businessTxID || business.Status != "ATIVA" {
			t.Errorf("PUT /cob/%s response = %+v, want active business charge", businessTxID, business)
		}
	})

	t.Run("idempotency", func(t *testing.T) {
		got := decodeCob(t, api.do(t, http.MethodPut, "/cob/"+txID, requestBody), http.StatusCreated)
		if got.TxID != created.TxID || !got.Calendar.Creation.Equal(created.Calendar.Creation) || got.Revision != created.Revision {
			t.Errorf("idempotent PUT /cob/%s response = %+v, want original response %+v", txID, got, created)
		}
		assertStatusContains(t, api.do(t, http.MethodPut, "/cob/"+txID, changedBody), http.StatusBadRequest, "CobOperacaoInvalida")
	})

	t.Run("read", func(t *testing.T) {
		got := decodeCob(t, api.do(t, http.MethodGet, "/cob/"+txID, nil), http.StatusOK)
		if got.TxID != txID || got.Revision != 0 {
			t.Errorf("GET /cob/%s response = %+v, want txid %s revision 0", txID, got, txID)
		}
		gotRevision := decodeCob(t, api.do(t, http.MethodGet, "/cob/"+txID+"?revisao=0", nil), http.StatusOK)
		if gotRevision.TxID != txID || gotRevision.Revision != 0 {
			t.Errorf("GET /cob/%s?revisao=0 response = %+v, want txid %s revision 0", txID, gotRevision, txID)
		}
		assertStatusContains(t, api.do(t, http.MethodGet, "/cob/"+missingTxID, nil), http.StatusNotFound, "CobNaoEncontrado")
		assertStatusContains(t, api.do(t, http.MethodGet, "/cob/"+txID+"?revisao=1", nil), http.StatusBadRequest, "CobConsultaInvalida")
		assertStatusContains(t, api.do(t, http.MethodGet, "/cob/"+txID+"?revisao=invalid", nil), http.StatusBadRequest, "CobConsultaInvalida")
	})

	t.Run("revise", func(t *testing.T) {
		got := decodeCob(t, api.do(t, http.MethodPatch, "/cob/"+txID, []byte(`{"valor":{"original":"20.00"}}`)), http.StatusOK)
		if got.Revision != 1 || got.Amount.Original != "20.00" {
			t.Errorf("PATCH /cob/%s response = %+v, want revision 1 with amount 20.00", txID, got)
		}
		original := decodeCob(t, api.do(t, http.MethodGet, "/cob/"+txID+"?revisao=0", nil), http.StatusOK)
		if original.Revision != 0 || original.Amount.Original != "10.00" {
			t.Errorf("GET /cob/%s?revisao=0 response = %+v, want revision 0 with amount 10.00", txID, original)
		}
		assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+txID, []byte(`{}`)), http.StatusBadRequest, "CobOperacaoInvalida")
		assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+missingTxID, []byte(`{"valor":{"original":"20.00"}}`)), http.StatusNotFound, "CobNaoEncontrado")
		if created.Location == nil {
			t.Fatal("created charge has no location")
		}
		body := fmt.Appendf(nil, `{"loc":{"id":%d}}`, created.Location.ID)
		location := decodeCob(t, api.do(t, http.MethodPatch, "/cob/"+txID, body), http.StatusOK)
		if location.Revision != 1 || location.Location == nil || location.Location.ID != created.Location.ID || location.Location.Type != "cob" {
			t.Errorf("PATCH /cob/%s location response = %+v, want original location without revision increment", txID, location)
		}
		assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+txID, []byte(`{"loc":{"id":9223372036854775807}}`)), 400, "CobOperacaoInvalida")
	})

	t.Run("list", func(t *testing.T) {
		query := url.Values{
			"inicio":                   {start},
			"fim":                      {end},
			"cpf":                      {cpf},
			"locationPresente":         {"true"},
			"status":                   {"ATIVA"},
			"paginacao.paginaAtual":    {"0"},
			"paginacao.itensPorPagina": {"1"},
		}
		got := decodeList(t, api.do(t, http.MethodGet, "/cob?"+query.Encode(), nil), http.StatusOK)
		if got.Parameters.Pagination.Total != 1 || got.Parameters.Pagination.PageCount != 1 || got.Parameters.Pagination.PageSize != 1 || len(got.Cobs) != 1 || got.Cobs[0].TxID != txID {
			t.Errorf("GET /cob query response = %+v, want one matching charge %s", got, txID)
		}
		businessQuery := url.Values{"inicio": {start}, "fim": {end}, "cnpj": {cnpj}, "locationPresente": {"true"}, "status": {"ATIVA"}}
		business := decodeList(t, api.do(t, http.MethodGet, "/cob?"+businessQuery.Encode(), nil), http.StatusOK)
		if business.Parameters.Pagination.Total != 1 || len(business.Cobs) != 1 || business.Cobs[0].TxID != businessTxID {
			t.Errorf("GET /cob business query response = %+v, want one matching charge %s", business, businessTxID)
		}
		assertStatusContains(t, api.do(t, http.MethodGet, "/cob", nil), http.StatusBadRequest, "CobConsultaInvalida")
		invalidQuery := url.Values{"inicio": {start}, "fim": {end}, "cpf": {cpf}, "cnpj": {"12345678000199"}}
		assertStatusContains(t, api.do(t, http.MethodGet, "/cob?"+invalidQuery.Encode(), nil), http.StatusBadRequest, "CobConsultaInvalida")
	})

	t.Run("remove", func(t *testing.T) {
		assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+txID, []byte(`{"status":"REMOVIDA_PELO_USUARIO_RECEBEDOR","valor":{"original":"30.00"}}`)), http.StatusBadRequest, "CobOperacaoInvalida")
		got := decodeCob(t, api.do(t, http.MethodPatch, "/cob/"+txID, []byte(`{"status":"REMOVIDA_PELO_USUARIO_RECEBEDOR"}`)), http.StatusOK)
		if got.Revision != 2 || got.Status != "REMOVIDA_PELO_USUARIO_RECEBEDOR" {
			t.Errorf("PATCH /cob/%s removal response = %+v, want removed revision 2", txID, got)
		}
		assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+txID, []byte(`{"valor":{"original":"30.00"}}`)), http.StatusBadRequest, "CobOperacaoInvalida")
		query := url.Values{"inicio": {start}, "fim": {end}, "cpf": {cpf}, "status": {"REMOVIDA_PELO_USUARIO_RECEBEDOR"}}
		listed := decodeList(t, api.do(t, http.MethodGet, "/cob?"+query.Encode(), nil), http.StatusOK)
		if listed.Parameters.Pagination.Total != 1 || len(listed.Cobs) != 1 || listed.Cobs[0].TxID != txID {
			t.Errorf("GET /cob removed query response = %+v, want one matching charge %s", listed, txID)
		}
	})
}

func (c client) do(t *testing.T, method, path string, body []byte) response {
	t.Helper()
	request, err := http.NewRequestWithContext(t.Context(), method, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("NewRequestWithContext(%s, %s) error = %v", method, path, err)
	}
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	token := c.token
	if token == "" {
		token = "simulator-dev-token"
	}
	request.Header.Set("Authorization", "Bearer "+token)
	res, err := c.http.Do(request)
	if err != nil {
		t.Fatalf("Do(%s, %s) error = %v", method, path, err)
	}
	t.Cleanup(func() { _ = res.Body.Close() })
	contents, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatalf("ReadAll(%s, %s) error = %v", method, path, err)
	}
	return response{status: res.StatusCode, body: contents}
}

func decodeCob(t *testing.T, res response, wantStatus int) cobResponse {
	t.Helper()
	if res.status != wantStatus {
		t.Fatalf("HTTP response status = %d, want %d; body = %s", res.status, wantStatus, res.body)
	}
	var got cobResponse
	if err := json.Unmarshal(res.body, &got); err != nil {
		t.Fatalf("Unmarshal(%s) error = %v", res.body, err)
	}
	return got
}

func decodeList(t *testing.T, res response, wantStatus int) listResponse {
	t.Helper()
	if res.status != wantStatus {
		t.Fatalf("HTTP response status = %d, want %d; body = %s", res.status, wantStatus, res.body)
	}
	var got listResponse
	if err := json.Unmarshal(res.body, &got); err != nil {
		t.Fatalf("Unmarshal(%s) error = %v", res.body, err)
	}
	return got
}

func assertStatusContains(t *testing.T, res response, wantStatus int, wantBody string) {
	t.Helper()
	if res.status != wantStatus || !strings.Contains(string(res.body), wantBody) {
		t.Errorf("HTTP response = (%d, %q), want (%d, containing %q)", res.status, res.body, wantStatus, wantBody)
	}
}

func randomTxID(t *testing.T) string {
	t.Helper()
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		t.Fatalf("rand.Read() error = %v", err)
	}
	return hex.EncodeToString(value[:])
}

func randomDigits(t *testing.T, length int) string {
	t.Helper()
	value := make([]byte, length)
	if _, err := rand.Read(value); err != nil {
		t.Fatalf("rand.Read() error = %v", err)
	}
	for index := range value {
		value[index] = '0' + value[index]%10
	}
	return string(value)
}

func TestIntegrationConfiguration(t *testing.T) {
	baseURL := os.Getenv("PSP_INTEGRATION_BASE_URL")
	if baseURL == "" {
		if os.Getenv("PSP_INTEGRATION_REQUIRED") == "true" {
			t.Fatal("PSP_INTEGRATION_BASE_URL required")
		}
		t.Skip("PSP_INTEGRATION_BASE_URL is not set")
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Scheme == "" || parsed.Host == "" {
		t.Errorf("url.Parse(%q) = (%v, %v), want absolute URL", baseURL, parsed, err)
	}
	if fmt.Sprint(parsed) != baseURL {
		t.Errorf("url.Parse(%q).String() = %q, want %q", baseURL, parsed, baseURL)
	}
}
