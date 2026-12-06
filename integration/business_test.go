package integration_test

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

func integrationClient(t *testing.T) client {
	t.Helper()
	base := os.Getenv("PSP_INTEGRATION_BASE_URL")
	if base == "" {
		if os.Getenv("PSP_INTEGRATION_REQUIRED") == "true" {
			t.Fatal("PSP_INTEGRATION_BASE_URL required")
		}
		t.Skip("PSP_INTEGRATION_BASE_URL is not set")
	}
	return client{baseURL: strings.TrimRight(base, "/"), http: &http.Client{Timeout: 10 * time.Second}}
}

func chargeBody(value string) []byte {
	return []byte(`{"calendario":{},"chave":"123e4567-e12b-12d1-a456-426655440000","valor":` + value + `}`)
}

// B2 CobValor: these cases exercise semantic constraints beyond OpenAPI shape.
func TestCobBusinessRulesIntegration(t *testing.T) {
	api := integrationClient(t)
	for _, tt := range []struct {
		name, value string
		status      int
	}{
		{"common fixed", `{"original":"10.00"}`, 201},
		{"common zero variable", `{"original":"0.00","modalidadeAlteracao":1}`, 201},
		{"cash fixed", `{"original":"0.00","retirada":{"saque":{"valor":"20.00","modalidadeAgente":"AGFSS","prestadorDoServicoDeSaque":"12345678"}}}`, 201},
		{"cash legacy agent", `{"original":"0.00","retirada":{"saque":{"valor":"20.00","modalidadeAgente":"AGPSS","prestadorDoServicoDeSaque":"12345678"}}}`, 201},
		{"cash variable", `{"original":"0.00","retirada":{"saque":{"valor":"0.00","modalidadeAlteracao":1,"modalidadeAgente":"AGTOT","prestadorDoServicoDeSaque":"12345678"}}}`, 201},
		{"change fixed", `{"original":"10.00","retirada":{"troco":{"valor":"5.00","modalidadeAgente":"AGTEC","prestadorDoServicoDeSaque":"12345678"}}}`, 201},
		{"change variable", `{"original":"10.00","retirada":{"troco":{"valor":"0.00","modalidadeAlteracao":1,"modalidadeAgente":"AGTOT","prestadorDoServicoDeSaque":"12345678"}}}`, 201},
		{"common zero fixed", `{"original":"0.00"}`, 400},
		{"cash purchase positive", `{"original":"1.00","retirada":{"saque":{"valor":"20.00","modalidadeAgente":"AGFSS","prestadorDoServicoDeSaque":"12345678"}}}`, 400},
		{"cash original variable", `{"original":"0.00","modalidadeAlteracao":1,"retirada":{"saque":{"valor":"20.00","modalidadeAgente":"AGFSS","prestadorDoServicoDeSaque":"12345678"}}}`, 400},
		{"change zero purchase", `{"original":"0.00","retirada":{"troco":{"valor":"5.00","modalidadeAgente":"AGTEC","prestadorDoServicoDeSaque":"12345678"}}}`, 400},
		{"change original variable", `{"original":"10.00","modalidadeAlteracao":1,"retirada":{"troco":{"valor":"5.00","modalidadeAgente":"AGTEC","prestadorDoServicoDeSaque":"12345678"}}}`, 400},
		{"zero fixed withdrawal", `{"original":"0.00","retirada":{"saque":{"valor":"0.00","modalidadeAgente":"AGFSS","prestadorDoServicoDeSaque":"12345678"}}}`, 400},
		{"change invalid agent", `{"original":"10.00","retirada":{"troco":{"valor":"5.00","modalidadeAgente":"AGFSS","prestadorDoServicoDeSaque":"12345678"}}}`, 400},
		{"both groups", `{"original":"0.00","retirada":{"saque":{"valor":"20.00","modalidadeAgente":"AGFSS","prestadorDoServicoDeSaque":"12345678"},"troco":{"valor":"5.00","modalidadeAgente":"AGTEC","prestadorDoServicoDeSaque":"12345678"}}}`, 400},
		{"missing provider", `{"original":"0.00","retirada":{"saque":{"valor":"20.00","modalidadeAgente":"AGFSS"}}}`, 400},
		{"suffix in amount", `{"original":"10.00garbage"}`, 400},
	} {
		t.Run(tt.name, func(t *testing.T) {
			txid := randomTxID(t)
			got := api.do(t, http.MethodPut, "/cob/"+txid, chargeBody(tt.value))
			if got.status != tt.status {
				t.Fatalf("PUT %s => (%d,%s), want %d", tt.name, got.status, got.body, tt.status)
			}
			if tt.status == 400 {
				assertStatusContains(t, api.do(t, http.MethodGet, "/cob/"+txid, nil), 404, "CobNaoEncontrado")
			}
		})
	}
}

func TestPatchAggregateIntegration(t *testing.T) {
	api := integrationClient(t)
	created := decodeCob(t, api.do(t, http.MethodPost, "/cob", []byte(`{"calendario":{},"chave":"123e4567-e12b-12d1-a456-426655440000","devedor":{"cpf":"12345678901","nome":"Teste"},"valor":{"original":"10.00"}}`)), 201)
	res := api.do(t, http.MethodPatch, "/cob/"+created.TxID, []byte(`{"devedor":{"cnpj":"AB123456000199","nome":"Empresa"}}`))
	assertStatusContains(t, res, 200, "AB123456000199")
	var got struct {
		Debtor map[string]string `json:"devedor"`
	}
	if err := json.Unmarshal(res.body, &got); err != nil {
		t.Fatal(err)
	}
	if _, exists := got.Debtor["cpf"]; exists {
		t.Errorf("PATCH devedor retained cpf: %s", res.body)
	}
	assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+created.TxID, []byte(`{"valor":{"original":"0.00"}}`)), 400, "CobOperacaoInvalida")
	after := decodeCob(t, api.do(t, http.MethodGet, "/cob/"+created.TxID, nil), 200)
	if after.Amount.Original != "10.00" || after.Revision != 1 {
		t.Errorf("rejected PATCH mutated charge: %+v", after)
	}
	cash := decodeCob(t, api.do(t, http.MethodPost, "/cob", chargeBody(`{"original":"0.00","retirada":{"saque":{"valor":"20.00","modalidadeAgente":"AGFSS","prestadorDoServicoDeSaque":"12345678"}}}`)), 201)
	assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+cash.TxID, []byte(`{"valor":{"modalidadeAlteracao":1}}`)), 400, "CobOperacaoInvalida")
	assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+cash.TxID, []byte(`{"valor":{"original":"10.00","retirada":{"troco":{"valor":"5.00","modalidadeAgente":"AGTEC","prestadorDoServicoDeSaque":"12345678"}}}}`)), 200, "troco")
}

func TestReceiverIsolationIntegration(t *testing.T) {
	api := integrationClient(t)
	other := api
	other.token = "simulator-second-token"
	id := randomTxID(t)
	first := decodeCob(t, api.do(t, http.MethodPut, "/cob/"+id, chargeBody(`{"original":"10.00"}`)), 201)
	assertStatusContains(t, other.do(t, http.MethodGet, "/cob/"+id, nil), 404, "CobNaoEncontrado")
	body := strings.ReplaceAll(string(chargeBody(`{"original":"20.00"}`)), "426655440000", "426655440001")
	second := decodeCob(t, other.do(t, http.MethodPut, "/cob/"+id, []byte(body)), 201)
	if first.Location == nil || second.Location == nil {
		t.Fatal("missing generated locations")
	}
	assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+id, fmt.Appendf(nil, `{"loc":{"id":%d}}`, second.Location.ID)), 400, "CobOperacaoInvalida")
	assertStatusContains(t, other.do(t, http.MethodPost, "/cob", chargeBody(`{"original":"10.00"}`)), 400, "CobOperacaoInvalida")
	third := decodeCob(t, api.do(t, http.MethodPost, "/cob", chargeBody(`{"original":"10.00"}`)), 201)
	assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+third.TxID, fmt.Appendf(nil, `{"loc":{"id":%d}}`, first.Location.ID)), 400, "CobOperacaoInvalida")
	r, err := api.http.Get(api.baseURL + "/cob/" + id)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Body.Close() })
	if r.StatusCode != 401 {
		t.Errorf("unauthenticated GET status=%d, want 401", r.StatusCode)
	}
}

func TestPixLifecycleIntegration(t *testing.T) {
	api := integrationClient(t)
	for _, tt := range []struct{ name, value, total, cash, nature, refund string }{
		{"common", `{"original":"10.00"}`, "10.00", "", "ORIGINAL", "10.00"},
		{"cash", `{"original":"0.00","retirada":{"saque":{"valor":"20.00","modalidadeAgente":"AGFSS","prestadorDoServicoDeSaque":"12345678"}}}`, "20.00", "20.00", "RETIRADA", "20.00"},
		{"change", `{"original":"10.00","retirada":{"troco":{"valor":"5.00","modalidadeAgente":"AGTEC","prestadorDoServicoDeSaque":"12345678"}}}`, "15.00", "5.00", "RETIRADA", "5.00"},
		{"variable cash", `{"original":"0.00","retirada":{"saque":{"valor":"0.00","modalidadeAlteracao":1,"modalidadeAgente":"AGFSS","prestadorDoServicoDeSaque":"12345678"}}}`, "25.00", "25.00", "RETIRADA", "25.00"},
		{"variable change", `{"original":"10.00","retirada":{"troco":{"valor":"0.00","modalidadeAlteracao":1,"modalidadeAgente":"AGTEC","prestadorDoServicoDeSaque":"12345678"}}}`, "17.00", "7.00", "ORIGINAL", "10.00"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			charge := decodeCob(t, api.do(t, http.MethodPost, "/cob", chargeBody(tt.value)), 201)
			e2e := randomTxID(t)
			command := map[string]any{"endToEndId": e2e, "txid": charge.TxID, "valor": tt.total, "cpf": "12345678901"}
			if tt.cash != "" {
				command["retirada"] = tt.cash
			}
			encoded, err := json.Marshal(command)
			if err != nil {
				t.Fatal(err)
			}
			assertStatusContains(t, api.do(t, http.MethodPost, "/simulator/pix", encoded), 201, e2e)
			assertStatusContains(t, api.do(t, http.MethodPost, "/simulator/pix", encoded), 201, e2e)
			linked := decodeCob(t, api.do(t, http.MethodGet, "/cob/"+charge.TxID, nil), 200)
			if linked.Status != "CONCLUIDA" {
				t.Errorf("settled charge status=%q, want CONCLUIDA", linked.Status)
			}
			assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+charge.TxID, []byte(`{"valor":{"original":"99.00"}}`)), 400, "CobOperacaoInvalida")
			assertStatusContains(t, api.do(t, http.MethodGet, "/pix/"+e2e, nil), 200, e2e)
			other := api
			other.token = "simulator-second-token"
			assertStatusContains(t, other.do(t, http.MethodGet, "/pix/"+e2e, nil), 404, "PixNaoEncontrado")
			start := time.Now().Add(-time.Hour).UTC().Format(time.RFC3339)
			end := time.Now().Add(time.Hour).UTC().Format(time.RFC3339)
			query := url.Values{"inicio": {start}, "fim": {end}, "txid": {charge.TxID}, "txIdPresente": {"true"}, "finalidadeMED": {"false"}}
			var listed pixspec.PixConsultados
			res := api.do(t, http.MethodGet, "/pix?"+query.Encode(), nil)
			if res.status != 200 {
				t.Fatalf("GET /pix=(%d,%s)", res.status, res.body)
			}
			if err := json.Unmarshal(res.body, &listed); err != nil {
				t.Fatal(err)
			}
			if listed.Parametros.Paginacao.QuantidadeTotalDeItens != 1 {
				t.Errorf("GET /pix total=%d, want 1", listed.Parametros.Paginacao.QuantidadeTotalDeItens)
			}
			refundPath := "/pix/" + e2e + "/devolucao/refund1"
			refund := fmt.Appendf(nil, `{"valor":"%s","natureza":"%s"}`, tt.refund, tt.nature)
			assertStatusContains(t, api.do(t, http.MethodPut, refundPath, refund), 201, "EM_PROCESSAMENTO")
			assertStatusContains(t, api.do(t, http.MethodPut, refundPath, refund), 201, "EM_PROCESSAMENTO")
			assertStatusContains(t, api.do(t, http.MethodPut, "/pix/"+e2e+"/devolucao/excess", refund), 400, "PixDevolucaoInvalida")
			assertStatusContains(t, api.do(t, http.MethodPatch, "/simulator"+refundPath, []byte(`{"status":"DEVOLVIDO"}`)), 200, "DEVOLVIDO")
			assertStatusContains(t, api.do(t, http.MethodGet, refundPath, nil), 200, "DEVOLVIDO")
			assertStatusContains(t, api.do(t, http.MethodGet, "/cob/"+charge.TxID, nil), 200, "DEVOLVIDO")
		})
	}
}

func TestRefundConcurrencyIntegration(t *testing.T) {
	api := integrationClient(t)
	e2e := randomTxID(t)
	assertStatusContains(t, api.do(t, http.MethodPost, "/simulator/pix", fmt.Appendf(nil, `{"endToEndId":"%s","valor":"10.00"}`, e2e)), 201, e2e)
	const requests = 10
	// Exactly one result per bounded worker; buffering prevents worker leaks
	// while the parent waits for all HTTP requests to finish.
	results := make(chan int, requests)
	var wg sync.WaitGroup
	for i := range requests {
		wg.Go(func() {
			req, err := http.NewRequestWithContext(t.Context(), http.MethodPut, api.baseURL+"/pix/"+e2e+"/devolucao/parallel"+strconv.Itoa(i), strings.NewReader(`{"valor":"2.00"}`))
			if err != nil {
				results <- 0
				return
			}
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer simulator-dev-token")
			res, err := api.http.Do(req)
			if err != nil {
				results <- 0
				return
			}
			_, readErr := io.Copy(io.Discard, res.Body)
			closeErr := res.Body.Close()
			if readErr != nil || closeErr != nil {
				results <- 0
				return
			}
			results <- res.StatusCode
		})
	}
	wg.Wait()
	close(results)
	counts := make(map[int]int)
	for code := range results {
		counts[code]++
	}
	if counts[201] != 5 || counts[400] != 5 || len(counts) != 2 {
		t.Errorf("parallel refunds status counts=%v, want {201:5,400:5}", counts)
	}
}

func TestRefundFailureAndWindowIntegration(t *testing.T) {
	api := integrationClient(t)
	e2e := randomTxID(t)
	assertStatusContains(t, api.do(t, http.MethodPost, "/simulator/pix", fmt.Appendf(nil, `{"endToEndId":"%s","valor":"10.00"}`, e2e)), 201, e2e)
	path := "/pix/" + e2e + "/devolucao/first"
	assertStatusContains(t, api.do(t, http.MethodPut, path, []byte(`{"valor":"10.00"}`)), 201, "EM_PROCESSAMENTO")
	assertStatusContains(t, api.do(t, http.MethodPut, path, []byte(`{"valor":"9.00"}`)), 400, "PixDevolucaoInvalida")
	assertStatusContains(t, api.do(t, http.MethodPatch, "/simulator"+path, []byte(`{"status":"NAO_REALIZADO"}`)), 200, "NAO_REALIZADO")
	assertStatusContains(t, api.do(t, http.MethodPatch, "/simulator"+path, []byte(`{"status":"DEVOLVIDO"}`)), 400, "RequisicaoInvalida")
	assertStatusContains(t, api.do(t, http.MethodPut, "/pix/"+e2e+"/devolucao/second", []byte(`{"valor":"10.00"}`)), 201, "EM_PROCESSAMENTO")
	old := randomTxID(t)
	assertStatusContains(t, api.do(t, http.MethodPost, "/simulator/pix", fmt.Appendf(nil, `{"endToEndId":"%s","valor":"10.00","horario":"%s"}`, old, time.Now().Add(-91*24*time.Hour).UTC().Format(time.RFC3339))), 201, old)
	assertStatusContains(t, api.do(t, http.MethodPut, "/pix/"+old+"/devolucao/late", []byte(`{"valor":"1.00"}`)), 400, "PixDevolucaoInvalida")
}

func TestDynamicQRIntegration(t *testing.T) {
	api := integrationClient(t)
	created := api.do(t, http.MethodPost, "/cob", chargeBody(`{"original":"10.00"}`))
	var charge pixspec.CobGerada
	if err := json.Unmarshal(created.body, &charge); err != nil || created.status != 201 {
		t.Fatalf("create charge=(%d,%s), error=%v", created.status, created.body, err)
	}
	if charge.Location == nil || charge.PixCopiaECola == nil {
		t.Fatal("missing location or BR Code")
	}
	// Independent TLV parser; verify the QR points to the persisted location.
	code := *charge.PixCopiaECola
	fields := parseTLV(t, code)
	merchant := parseTLV(t, fields["26"])
	u, err := url.Parse(*charge.Location)
	if err != nil {
		t.Fatal(err)
	}
	if merchant["25"] != u.Host+u.Path || fields["53"] != "986" || fields["58"] != "BR" {
		t.Errorf("BR Code fields=%v", fields)
	}
	// Verify CRC using the standard polynomial's bitwise recurrence.
	var crc uint32 = 0xffff
	for _, b := range []byte(code[:len(code)-4]) {
		crc ^= uint32(b) << 8
		for range 8 {
			crc <<= 1
			if crc&0x10000 != 0 {
				crc ^= 0x11021
			}
		}
	}
	if fmt.Sprintf("%04X", crc) != fields["63"] {
		t.Errorf("BR Code CRC=%s, want %04X", fields["63"], crc)
	}
	signed := api.do(t, http.MethodGet, u.Path, nil)
	if signed.status != 200 {
		t.Fatalf("payload=(%d,%s)", signed.status, signed.body)
	}
	parts := strings.Split(string(signed.body), ".")
	if len(parts) != 3 {
		t.Fatalf("JWS has %d parts, want 3", len(parts))
	}
	keys := api.do(t, http.MethodGet, "/qr-jwks", nil)
	var jwks struct{ Keys []struct{ X, Y, Kid string } }
	if err := json.Unmarshal(keys.body, &jwks); err != nil || len(jwks.Keys) != 1 {
		t.Fatalf("JWKS=%s,error=%v", keys.body, err)
	}
	x, err := base64.RawURLEncoding.DecodeString(jwks.Keys[0].X)
	if err != nil {
		t.Fatal(err)
	}
	y, err := base64.RawURLEncoding.DecodeString(jwks.Keys[0].Y)
	if err != nil {
		t.Fatal(err)
	}
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil || len(signature) != 64 {
		t.Fatal("invalid ES256 signature encoding")
	}
	public := ecdsa.PublicKey{Curve: elliptic.P256(), X: new(big.Int).SetBytes(x), Y: new(big.Int).SetBytes(y)}
	digest := sha256.Sum256([]byte(parts[0] + "." + parts[1]))
	if !ecdsa.Verify(&public, digest[:], new(big.Int).SetBytes(signature[:32]), new(big.Int).SetBytes(signature[32:])) {
		t.Error("JWS verification failed")
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	var value pixspec.CobPayload
	if err := json.Unmarshal(payload, &value); err != nil {
		t.Fatal(err)
	}
	if value.Txid != charge.Txid || value.Calendario.Apresentacao.IsZero() {
		t.Errorf("payload missing txid/presentation time: %s", payload)
	}
	assertStatusContains(t, api.do(t, http.MethodPatch, "/cob/"+charge.Txid, []byte(`{"status":"REMOVIDA_PELO_USUARIO_RECEBEDOR"}`)), 200, "REMOVIDA")
	assertStatusContains(t, api.do(t, http.MethodGet, u.Path, nil), 410, "CobPayloadNaoEncontrado")
}

func parseTLV(t *testing.T, code string) map[string]string {
	t.Helper()
	fields := make(map[string]string)
	for len(code) > 0 {
		if len(code) < 4 {
			t.Fatalf("invalid TLV tail %q", code)
		}
		n, err := strconv.Atoi(code[2:4])
		if err != nil || len(code) < 4+n {
			t.Fatalf("invalid TLV length %q", code)
		}
		fields[code[:2]] = code[4 : 4+n]
		code = code[4+n:]
	}
	return fields
}
