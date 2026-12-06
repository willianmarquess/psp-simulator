package pix

import (
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestSettlementTimingAndComponents(t *testing.T) {
	created := time.Date(2026, 12, 5, 12, 0, 0, 0, time.UTC)
	charge := []byte(fmt.Sprintf(`{"txid":"0123456789abcdef0123456789abcdef","revisao":0,"status":"ATIVA","chave":"key","calendario":{"criacao":"%s","expiracao":60},"valor":{"original":"10.00","retirada":{"troco":{"valor":"5.00","modalidadeAgente":"AGTEC","prestadorDoServicoDeSaque":"12345678"}}}}`, created.Format(time.RFC3339)))
	cash := "5.00"
	request := Receipt{EndToEndID: "0123456789abcdef0123456789abcdef", TxID: "0123456789abcdef0123456789abcdef", Key: "key", Amount: "15.00", Withdrawal: &cash}
	settled, err := Settle(charge, request, created.Add(59*time.Second))
	if err != nil || settled.Purchase != 1000 || settled.Cash != 500 {
		t.Fatalf("Settle(before expiration)=(%+v,%v), want purchase 1000/cash 500", settled, err)
	}
	if _, err := Settle(charge, request, created.Add(time.Minute)); !errors.Is(err, ErrInvalid) {
		t.Errorf("Settle(at expiration)=%v, want ErrInvalid", err)
	}
	request.Amount = "14.99"
	if _, err := Settle(charge, request, created); !errors.Is(err, ErrInvalid) {
		t.Errorf("Settle(wrong purchase)=%v, want ErrInvalid", err)
	}
}
