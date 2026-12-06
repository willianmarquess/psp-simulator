package simulator

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/willianmarquess/psp-simulator/internal/identity"
	"github.com/willianmarquess/psp-simulator/internal/pix"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

type paymentStub struct {
	result    pixspec.DevolucaoStatus
	completed string
}

func (*paymentStub) Receive(context.Context, pix.Receipt) (pixspec.Pix, error) {
	return pixspec.Pix{}, ErrInvalid
}
func (p *paymentStub) Refund(context.Context, string, string, pixspec.DevolucaoSolicitada) (pixspec.Devolucao, error) {
	return pixspec.Devolucao{Status: p.result}, nil
}
func (p *paymentStub) CompleteRefund(_ context.Context, _, _, status string) (pixspec.Devolucao, error) {
	p.completed = status
	return pixspec.Devolucao{Status: pixspec.DevolucaoStatus(status)}, nil
}

func TestSpontaneousRefundHonorsConfiguredOutcome(t *testing.T) {
	for _, tt := range []struct {
		initial pixspec.DevolucaoStatus
		want    string
	}{
		{"EM_PROCESSAMENTO", "NAO_REALIZADO"},
		{"NAO_REALIZADO", ""},
		{"DEVOLVIDO", ""},
	} {
		payments := &paymentStub{result: tt.initial}
		worker := Worker{Payments: payments, Clients: []identity.Client{{Receiver: "test", Keys: []string{"key"}}}}
		data, err := json.Marshal(Command{EndToEndID: "payment", RefundID: "spontaneous", Status: "NAO_REALIZADO", Refund: &pixspec.DevolucaoSolicitada{Valor: "1.00"}})
		if err != nil {
			t.Fatal(err)
		}
		if err := worker.execute(t.Context(), Job{Receiver: "test", Kind: "SPONTANEOUS", Data: data}); err != nil {
			t.Fatal(err)
		}
		if payments.completed != tt.want {
			t.Errorf("spontaneous initial=%s completion=%q,want %q", tt.initial, payments.completed, tt.want)
		}
	}
}
