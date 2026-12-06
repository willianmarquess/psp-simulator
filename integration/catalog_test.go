package integration_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/willianmarquess/psp-simulator/internal/money"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
	"github.com/willianmarquess/psp-simulator/internal/simulator"
)

type catalogEntry struct {
	ID            string             `json:"id"`
	Configuration simulator.Scenario `json:"configuracao"`
	Charge        json.RawMessage    `json:"cobranca"`
	ManualPayment *json.RawMessage   `json:"pagamentoManual"`
	Patch         json.RawMessage    `json:"patchGateway"`
	Expires       bool               `json:"aguardarExpiracao"`
	Refunds       []struct {
		ID         string                      `json:"id"`
		Body       pixspec.DevolucaoSolicitada `json:"corpo"`
		Conclusion *struct {
			Status string `json:"status"`
		} `json:"conclusaoManual"`
	} `json:"devolucoes"`
}

func basicCatalog(t *testing.T) []catalogEntry {
	t.Helper()
	data, err := os.ReadFile("../scenarios/basicos.json")
	if err != nil {
		t.Fatal(err)
	}
	var document struct {
		Version int            `json:"versao"`
		Entries []catalogEntry `json:"cenarios"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		t.Fatal(err)
	}
	if document.Version != 1 || len(document.Entries) != 20 {
		t.Fatalf("catalog version/count=%d/%d, want 1/20", document.Version, len(document.Entries))
	}
	return document.Entries
}

func presetCharge(t *testing.T, entry catalogEntry) []byte {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(entry.Charge, &fields); err != nil {
		t.Fatal(err)
	}
	fields["chave"] = json.RawMessage(`"123e4567-e12b-12d1-a456-426655440000"`)
	data, err := json.Marshal(fields)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func TestBasicCatalogDefinition(t *testing.T) {
	spec, err := os.ReadFile("../api/openapi/bacen/pix-2.10.0.yaml")
	if err != nil {
		t.Fatal(err)
	}
	validator, err := pixspec.NewValidator(spec)
	if err != nil {
		t.Fatal(err)
	}
	ids := make(map[string]bool)
	amounts := make(map[string]bool)
	for _, entry := range basicCatalog(t) {
		t.Run(entry.ID, func(t *testing.T) {
			if ids[entry.ID] || amounts[entry.Configuration.Amount] {
				t.Fatalf("duplicate catalog entry %s/%s", entry.ID, entry.Configuration.Amount)
			}
			ids[entry.ID] = true
			amounts[entry.Configuration.Amount] = true
			if err := entry.Configuration.Normalize(); err != nil {
				t.Fatalf("Normalize(%s)=%v", entry.ID, err)
			}
			request, err := validator.ValidateCobCreate(presetCharge(t, entry))
			if err != nil {
				t.Fatalf("catalog %s invalid charge: %v", entry.ID, err)
			}
			total, err := money.Parse(request.Valor.Original)
			if err != nil {
				t.Fatal(err)
			}
			if request.Valor.Retirada != nil {
				data, err := json.Marshal(request.Valor.Retirada)
				if err != nil {
					t.Fatal(err)
				}
				var groups map[string]struct {
					Amount string `json:"valor"`
				}
				if err := json.Unmarshal(data, &groups); err != nil {
					t.Fatal(err)
				}
				for _, group := range groups {
					cash, err := money.Parse(group.Amount)
					if err != nil {
						t.Fatal(err)
					}
					total += cash
				}
			}
			if money.Format(total) != entry.Configuration.Amount {
				t.Errorf("catalog %s total=%s, want %s", entry.ID, money.Format(total), entry.Configuration.Amount)
			}
		})
	}
}

func TestBasicCatalogIntegration(t *testing.T) {
	api := integrationClient(t)
	destination := os.Getenv("PSP_INTEGRATION_WEBHOOK_URL")
	if destination == "" {
		if os.Getenv("PSP_INTEGRATION_REQUIRED") == "true" {
			t.Fatal("PSP_INTEGRATION_WEBHOOK_URL required")
		}
		t.Skip("webhook URL not configured")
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
	received := make(map[string]bool)
	notifiedRefunds := make(map[string]pixspec.Devolucao)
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
		for _, payment := range body.Pix {
			if payment.Txid != nil && (payment.Devolucoes == nil || len(*payment.Devolucoes) == 0) {
				received[*payment.Txid] = true
			}
			if payment.Devolucoes != nil {
				for _, refund := range *payment.Devolucoes {
					notifiedRefunds[payment.EndToEndId+":"+refund.Id] = refund
				}
			}
		}
		w.WriteHeader(200)
	}))
	sink.Listener = listener
	sink.Start()
	t.Cleanup(sink.Close)
	key := "123e4567-e12b-12d1-a456-426655440000"
	previousWebhook := api.do(t, http.MethodGet, "/webhook/"+key, nil)
	var previousURL struct {
		URL string `json:"webhookUrl"`
	}
	if previousWebhook.status == 200 {
		if err := json.Unmarshal(previousWebhook.body, &previousURL); err != nil {
			t.Fatal(err)
		}
	} else if previousWebhook.status != 404 {
		t.Fatalf("read old webhook: %d %s", previousWebhook.status, previousWebhook.body)
	}
	t.Cleanup(func() {
		if previousURL.URL != "" {
			restoreCatalogResource(t, api, http.MethodPut, "/webhook/"+key, []byte(fmt.Sprintf(`{"webhookUrl":%q}`, previousURL.URL)))
		} else {
			cleanupRequest(t, api, "/webhook/"+key)
		}
	})
	assertStatusContains(t, api.do(t, http.MethodPut, "/webhook/"+key, []byte(fmt.Sprintf(`{"webhookUrl":%q}`, destination))), 200, "")
	old := api.do(t, http.MethodGet, "/simulator/scenarios", nil)
	var oldScenarios []simulator.Scenario
	if old.status != 200 {
		t.Fatalf("GET scenarios=%d %s", old.status, old.body)
	}
	if err := json.Unmarshal(old.body, &oldScenarios); err != nil {
		t.Fatal(err)
	}
	previous := make(map[string]simulator.Scenario)
	for _, scenario := range oldScenarios {
		previous[scenario.Amount] = scenario
	}
	type fixture struct {
		Entry   catalogEntry
		Charge  cobResponse
		Payment pixspec.Pix
	}
	fixtures := make([]fixture, 0)
	for _, entry := range basicCatalog(t) {
		data, err := json.Marshal(entry.Configuration)
		if err != nil {
			t.Fatal(err)
		}
		saved := api.do(t, http.MethodPost, "/simulator/scenarios", data)
		if saved.status != 201 {
			t.Fatalf("seed %s=(%d,%s)", entry.ID, saved.status, saved.body)
		}
		var config simulator.Scenario
		if err := json.Unmarshal(saved.body, &config); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if prior, ok := previous[config.Amount]; ok {
				data, err := json.Marshal(prior)
				if err != nil {
					t.Error(err)
					return
				}
				restoreCatalogResource(t, api, http.MethodPost, "/simulator/scenarios", data)
			} else {
				cleanupRequest(t, api, fmt.Sprintf("/simulator/scenarios/%d", config.ID))
			}
		})
		charge := decodeCob(t, api.do(t, http.MethodPost, "/cob", presetCharge(t, entry)), 201)
		fixtures = append(fixtures, fixture{Entry: entry, Charge: charge})
	}
	for _, f := range fixtures {
		if len(f.Entry.Patch) > 0 {
			assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+f.Charge.TxID, f.Entry.Patch), 200, "")
		}
		if f.Entry.ManualPayment != nil && f.Entry.ID != "cob-ativa" {
			assertStatusContains(t, api.do(t, http.MethodPost, "/simulator/cob/"+f.Charge.TxID+"/pagar", *f.Entry.ManualPayment), 201, "endToEndId")
		}
	}
	for i := range fixtures {
		f := &fixtures[i]
		if f.Entry.Expires {
			current := decodeCob(t, api.do(t, http.MethodGet, "/cob/"+f.Charge.TxID, nil), 200)
			eventually(t, func() bool {
				return !time.Now().Before(current.Calendar.Creation.Add(time.Duration(current.Calendar.Expiration) * time.Second))
			})
			assertStatusContains(t, api.do(t, http.MethodPost, "/simulator/cob/"+f.Charge.TxID+"/pagar", nil), 400, "RequisicaoInvalida")
			after := decodeCob(t, api.do(t, http.MethodGet, "/cob/"+f.Charge.TxID, nil), 200)
			if after.Status != "ATIVA" {
				t.Errorf("expired %s status=%s, want ATIVA", f.Entry.ID, after.Status)
			}
			var document struct {
				Location string `json:"location"`
			}
			res := api.do(t, http.MethodGet, "/cob/"+f.Charge.TxID, nil)
			if err := json.Unmarshal(res.body, &document); err != nil {
				t.Fatal(err)
			}
			location, err := url.Parse(document.Location)
			if err != nil {
				t.Fatal(err)
			}
			assertStatusContains(t, api.do(t, http.MethodGet, location.Path, nil), 410, "CobPayloadNaoEncontrado")
			continue
		}
		if f.Entry.ID == "cob-ativa" || f.Entry.ID == "cob-remocao" {
			continue
		}
		eventually(t, func() bool {
			res := api.do(t, http.MethodGet, "/cob/"+f.Charge.TxID, nil)
			var document struct {
				Status string        `json:"status"`
				Pix    []pixspec.Pix `json:"pix"`
			}
			if err := json.Unmarshal(res.body, &document); err != nil {
				t.Fatal(err)
			}
			if document.Status == "CONCLUIDA" && len(document.Pix) == 1 {
				f.Payment = document.Pix[0]
				return true
			}
			return false
		})
		eventually(t, func() bool { mu.Lock(); defer mu.Unlock(); return received[f.Charge.TxID] })
		if f.Entry.ID == "saque-alteravel" && f.Payment.Valor != "25.13" {
			t.Errorf("altered cash payment=%s,want 25.13", f.Payment.Valor)
		}
		if f.Entry.ID == "troco-alteravel" && f.Payment.Valor != "32.13" {
			t.Errorf("altered change payment=%s,want 32.13", f.Payment.Valor)
		}
		for _, refund := range f.Entry.Refunds {
			data, err := json.Marshal(refund.Body)
			if err != nil {
				t.Fatal(err)
			}
			res := api.do(t, http.MethodPut, "/pix/"+f.Payment.EndToEndId+"/devolucao/"+refund.ID, data)
			expected := "EM_PROCESSAMENTO"
			if f.Entry.Configuration.RefundMode == "SINCRONO" {
				expected = "DEVOLVIDO"
			}
			assertStatusContains(t, res, 201, expected)
			if refund.Conclusion != nil {
				data, err := json.Marshal(refund.Conclusion)
				if err != nil {
					t.Fatal(err)
				}
				assertStatusContains(t, api.do(t, http.MethodPatch, "/simulator/pix/"+f.Payment.EndToEndId+"/devolucao/"+refund.ID, data), 200, refund.Conclusion.Status)
			}
		}
	}
	for _, f := range fixtures {
		for _, refund := range f.Entry.Refunds {
			wanted := "DEVOLVIDO"
			if f.Entry.Configuration.RefundResult != "" {
				wanted = f.Entry.Configuration.RefundResult
			}
			eventually(t, func() bool {
				mu.Lock()
				defer mu.Unlock()
				value, ok := notifiedRefunds[f.Payment.EndToEndId+":"+refund.ID]
				return ok && string(value.Status) == wanted && value.Valor == refund.Body.Valor && value.Natureza != nil && string(*value.Natureza) == string(*refund.Body.Natureza)
			})
		}
		if spontaneous := f.Entry.Configuration.Spontaneous; spontaneous != nil {
			eventually(t, func() bool {
				mu.Lock()
				defer mu.Unlock()
				value, ok := notifiedRefunds[f.Payment.EndToEndId+":spontaneous"]
				return ok && value.Status == "DEVOLVIDO" && value.Valor == spontaneous.Amount && value.Natureza != nil && string(*value.Natureza) == spontaneous.Nature
			})
		}
		if f.Entry.ID == "cob-ativa" || f.Entry.ID == "cob-remocao" || f.Entry.Expires {
			mu.Lock()
			unexpected := received[f.Charge.TxID]
			mu.Unlock()
			if unexpected {
				t.Errorf("unpaid fixture %s received payment callback", f.Entry.ID)
			}
			current := decodeCob(t, api.do(t, http.MethodGet, "/cob/"+f.Charge.TxID, nil), 200)
			wanted := "ATIVA"
			if f.Entry.ID == "cob-remocao" {
				wanted = "REMOVIDA_PELO_USUARIO_RECEBEDOR"
			}
			if current.Status != wanted {
				t.Errorf("fixture %s status=%s,want %s", f.Entry.ID, current.Status, wanted)
			}
		}
	}
}

func restoreCatalogResource(t *testing.T, api client, method, path string, body []byte) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, method, api.baseURL+path, bytes.NewReader(body))
	if err != nil {
		t.Error(err)
		return
	}
	request.Header.Set("Authorization", "Bearer simulator-dev-token")
	request.Header.Set("Content-Type", "application/json")
	response, err := api.http.Do(request)
	if err != nil {
		t.Error(err)
		return
	}
	if err := response.Body.Close(); err != nil {
		t.Error(err)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 {
		t.Errorf("restore %s %s status=%d", method, path, response.StatusCode)
	}
}
