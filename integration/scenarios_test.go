package integration_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/willianmarquess/psp-simulator/internal/pixspec"
	"github.com/willianmarquess/psp-simulator/internal/simulator"
)

func TestScenariosAndWebhooksIntegration(t *testing.T) {
	api := integrationClient(t)
	destination := os.Getenv("PSP_INTEGRATION_WEBHOOK_URL")
	if destination == "" {
		if os.Getenv("PSP_INTEGRATION_REQUIRED") == "true" {
			t.Fatal("PSP_INTEGRATION_WEBHOOK_URL required")
		}
		t.Skip("PSP_INTEGRATION_WEBHOOK_URL is not set")
	}
	u, err := url.Parse(destination)
	if err != nil {
		t.Fatal(err)
	}
	listener, err := net.Listen("tcp", ":"+u.Port())
	if err != nil {
		t.Fatal(err)
	}
	var mu sync.Mutex
	events := make([]pixspec.Pix, 0)
	attempts := make(map[string]int)
	failedID := ""
	sink := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer r.Body.Close()
		if r.Method != "POST" || r.URL.Path != "/hooks/pix" {
			w.WriteHeader(404)
			return
		}
		var body struct {
			Pix []pixspec.Pix `json:"pix"`
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(400)
			return
		}
		mu.Lock()
		defer mu.Unlock()
		id := r.Header.Get("X-PSP-Simulator-Event-ID")
		attempts[id]++
		if failedID == "" {
			failedID = id
			w.WriteHeader(500)
			return
		}
		events = append(events, body.Pix...)
		w.WriteHeader(200)
	}))
	sink.Listener = listener
	sink.Start()
	t.Cleanup(sink.Close)
	key := "123e4567-e12b-12d1-a456-426655440000"
	assertStatusContains(t, api.do(t, http.MethodPut, "/webhook/"+key, []byte(`{"webhookUrl":"http://169.254.169.254/latest"}`)), 400, "WebhookOperacaoInvalida")
	assertStatusContains(t, api.do(t, http.MethodPut, "/webhook/"+key, fmt.Appendf(nil, `{"webhookUrl":"%s"}`, destination)), 200, "")
	t.Cleanup(func() { cleanupRequest(t, api, "/webhook/"+key) })
	assertStatusContains(t, api.do(t, http.MethodGet, "/webhook/"+key, nil), 200, destination)
	assertStatusContains(t, api.do(t, http.MethodGet, "/webhook", nil), 200, "webhooks")
	other := api
	other.token = "simulator-second-token"
	assertStatusContains(t, other.do(t, http.MethodGet, "/webhook/"+key, nil), 404, "WebhookNaoEncontrado")

	createScenario := func(t *testing.T, fields map[string]any) simulator.Scenario {
		t.Helper()
		fields["nome"] = t.Name()
		fields["valor"] = "100" + randomDigits(t, 5) + ".01"
		data, err := json.Marshal(fields)
		if err != nil {
			t.Fatal(err)
		}
		res := api.do(t, http.MethodPost, "/simulator/scenarios", data)
		if res.status != 201 {
			t.Fatalf("create scenario=(%d,%s)", res.status, res.body)
		}
		var scenario simulator.Scenario
		if err := json.Unmarshal(res.body, &scenario); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cleanupRequest(t, api, fmt.Sprintf("/simulator/scenarios/%d", scenario.ID)) })
		return scenario
	}
	waitPayment := func(t *testing.T, txid string) pixspec.Pix {
		t.Helper()
		var payment pixspec.Pix
		eventually(t, func() bool {
			res := api.do(t, http.MethodGet, "/cob/"+txid, nil)
			var document struct {
				Status string        `json:"status"`
				Pix    []pixspec.Pix `json:"pix"`
			}
			if err := json.Unmarshal(res.body, &document); err != nil {
				t.Fatal(err)
			}
			if document.Status == "CONCLUIDA" && len(document.Pix) == 1 {
				payment = document.Pix[0]
				return true
			}
			return false
		})
		return payment
	}
	waitNotification := func(t *testing.T, e2e, refundID, status string) {
		t.Helper()
		eventually(t, func() bool {
			mu.Lock()
			defer mu.Unlock()
			for _, payment := range events {
				if payment.EndToEndId != e2e {
					continue
				}
				if refundID == "" {
					return true
				}
				if payment.Devolucoes != nil {
					for _, refund := range *payment.Devolucoes {
						if refund.Id == refundID && string(refund.Status) == status {
							return true
						}
					}
				}
			}
			return false
		})
	}

	t.Run("delayed payment and asynchronous refund", func(t *testing.T) {
		scenario := createScenario(t, map[string]any{"pagamentoAposSegundos": 1, "devolucaoModo": "ASSINCRONO", "devolucaoAposSegundos": 1})
		charge := decodeCob(t, api.do(t, http.MethodPost, "/cob", chargeBody(`{"original":"`+scenario.Amount+`"}`)), 201)
		payment := waitPayment(t, charge.TxID)
		waitNotification(t, payment.EndToEndId, "", "")
		path := "/pix/" + payment.EndToEndId + "/devolucao/async"
		assertStatusContains(t, api.do(t, http.MethodPut, path, []byte(`{"valor":"1.00"}`)), 201, "EM_PROCESSAMENTO")
		waitNotification(t, payment.EndToEndId, "async", "DEVOLVIDO")
		assertStatusContains(t, api.do(t, http.MethodGet, path, nil), 200, "DEVOLVIDO")
	})
	t.Run("before expiry and synchronous refund", func(t *testing.T) {
		scenario := createScenario(t, map[string]any{"pagamentoAntesExpirarSegundos": 2, "devolucaoModo": "SINCRONO"})
		body := strings.Replace(string(chargeBody(`{"original":"`+scenario.Amount+`"}`)), `"calendario":{}`, `"calendario":{"expiracao":5}`, 1)
		charge := decodeCob(t, api.do(t, http.MethodPost, "/cob", []byte(body)), 201)
		payment := waitPayment(t, charge.TxID)
		if !payment.Horario.Before(charge.Calendar.Creation.Add(5 * time.Second)) {
			t.Error("automatic payment was not before expiration")
		}
		assertStatusContains(t, api.do(t, http.MethodPut, "/pix/"+payment.EndToEndId+"/devolucao/sync", []byte(`{"valor":"1.00"}`)), 201, "DEVOLVIDO")
		waitNotification(t, payment.EndToEndId, "sync", "DEVOLVIDO")
	})
	t.Run("spontaneous refund without gateway request", func(t *testing.T) {
		scenario := createScenario(t, map[string]any{"pagamentoAposSegundos": 0, "devolucaoEspontanea": map[string]any{"aposSegundos": 1, "valor": "1.00", "natureza": "ORIGINAL"}})
		charge := decodeCob(t, api.do(t, http.MethodPost, "/cob", chargeBody(`{"original":"`+scenario.Amount+`"}`)), 201)
		payment := waitPayment(t, charge.TxID)
		waitNotification(t, payment.EndToEndId, "spontaneous", "DEVOLVIDO")
		assertStatusContains(t, api.do(t, http.MethodGet, "/pix/"+payment.EndToEndId+"/devolucao/spontaneous", nil), 200, "DEVOLVIDO")
	})
	t.Run("manual payment convenience route", func(t *testing.T) {
		charge := decodeCob(t, api.do(t, http.MethodPost, "/cob", chargeBody(`{"original":"10.00"}`)), 201)
		assertStatusContains(t, api.do(t, http.MethodPost, "/simulator/cob/"+charge.TxID+"/pagar", nil), 201, "endToEndId")
		assertStatusContains(t, api.do(t, http.MethodGet, "/cob/"+charge.TxID, nil), 200, "CONCLUIDA")
	})
	mu.Lock()
	retried := failedID != "" && attempts[failedID] >= 2
	mu.Unlock()
	if !retried {
		t.Error("webhook retry did not retain the same event id")
	}
	assertStatusContains(t, api.do(t, http.MethodGet, "/simulator/jobs", nil), 200, "WEBHOOK")
	assertStatusContains(t, api.do(t, http.MethodGet, "/simulator/scenarios", nil), 200, "[")
}

func eventually(t *testing.T, condition func() bool) {
	t.Helper()
	deadline := time.NewTimer(15 * time.Second)
	defer deadline.Stop()
	ticker := time.NewTicker(100 * time.Millisecond)
	defer ticker.Stop()
	for {
		if condition() {
			return
		}
		select {
		case <-deadline.C:
			t.Fatal("condition not met within 15 seconds")
		case <-ticker.C:
		case <-t.Context().Done():
			t.Fatal("test context canceled")
		}
	}
}

func cleanupRequest(t *testing.T, api client, path string) {
	t.Helper()
	// testing.T.Context is canceled before Cleanup runs. Cleanup gets its own
	// bounded lifetime so fixture removal does not spuriously fail the suite.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodDelete, api.baseURL+path, nil)
	if err != nil {
		t.Error(err)
		return
	}
	request.Header.Set("Authorization", "Bearer simulator-dev-token")
	response, err := api.http.Do(request)
	if err != nil {
		t.Errorf("cleanup DELETE %s: %v", path, err)
		return
	}
	if err := response.Body.Close(); err != nil {
		t.Error(err)
	}
	if response.StatusCode != 204 {
		t.Errorf("cleanup DELETE %s status=%d,want 204", path, response.StatusCode)
	}
}
