package pix

import (
	"encoding/json"
	"time"

	"github.com/willianmarquess/psp-simulator/internal/money"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

// Settlement is the payment and resulting charge committed in one transaction.
type Settlement struct {
	Payment  pixspec.Pix
	Charge   []byte
	Purchase int64
	Cash     int64
}

// Settle checks effective payment amounts against a locked charge. A nil charge
// represents an unlinked ordinary Pix; it cannot carry a withdrawal component.
func Settle(charge []byte, request Receipt, now time.Time) (Settlement, error) {
	total, err := money.Parse(request.Amount)
	if err != nil || total <= 0 {
		return Settlement{}, ErrInvalid
	}
	paidAt := now
	if request.Time != nil {
		paidAt = request.Time.UTC()
	}
	result := Settlement{Payment: pixspec.Pix{EndToEndId: request.EndToEndID, Horario: paidAt, Valor: request.Amount, Chave: &request.Key}, Purchase: total}
	if charge == nil {
		if request.Withdrawal != nil {
			return Settlement{}, ErrInvalid
		}
		return result, nil
	}
	var document struct {
		Status   string `json:"status"`
		Key      string `json:"chave"`
		Calendar struct {
			Created    time.Time `json:"criacao"`
			Expiration int32     `json:"expiracao"`
		} `json:"calendario"`
		Amount struct {
			Original   string `json:"original"`
			Mode       int32  `json:"modalidadeAlteracao"`
			Withdrawal *struct {
				Cash   *component `json:"saque"`
				Change *component `json:"troco"`
			} `json:"retirada"`
		} `json:"valor"`
	}
	if err := json.Unmarshal(charge, &document); err != nil {
		return Settlement{}, err
	}
	if document.Status != "ATIVA" || document.Key != request.Key || paidAt.Before(document.Calendar.Created) || !paidAt.Before(document.Calendar.Created.Add(time.Duration(document.Calendar.Expiration)*time.Second)) || !now.Before(document.Calendar.Created.Add(time.Duration(document.Calendar.Expiration)*time.Second)) {
		return Settlement{}, ErrInvalid
	}
	components := make(map[string]any)
	var selected *component
	componentName := ""
	if document.Amount.Withdrawal != nil {
		selected = document.Amount.Withdrawal.Cash
		componentName = "saque"
		if document.Amount.Withdrawal.Change != nil {
			selected = document.Amount.Withdrawal.Change
			componentName = "troco"
		}
		if selected == nil {
			return Settlement{}, ErrInvalid
		}
		cashText := selected.Amount
		if request.Withdrawal != nil {
			cashText = *request.Withdrawal
		}
		cash, err := money.Parse(cashText)
		if err != nil || cash <= 0 || cash > total {
			return Settlement{}, ErrInvalid
		}
		suggested, err := money.Parse(selected.Amount)
		if err != nil || (selected.Mode == 0 && cash != suggested) {
			return Settlement{}, ErrInvalid
		}
		result.Cash = cash
		result.Purchase = total - cash
		components[componentName] = map[string]any{"valor": cashText, "modalidadeAgente": selected.Agent, "prestadorDoServicoDeSaque": selected.Provider}
	} else if request.Withdrawal != nil {
		return Settlement{}, ErrInvalid
	}
	original, err := money.Parse(document.Amount.Original)
	if err != nil || (document.Amount.Mode == 0 && result.Purchase != original) {
		return Settlement{}, ErrInvalid
	}
	components["original"] = map[string]string{"valor": money.Format(result.Purchase)}
	encoded, err := json.Marshal(components)
	if err != nil {
		return Settlement{}, err
	}
	var value pixspec.Pix_ComponentesValor
	if err := json.Unmarshal(encoded, &value); err != nil {
		return Settlement{}, err
	}
	result.Payment.ComponentesValor = &value
	result.Payment.Txid = &request.TxID
	var current map[string]json.RawMessage
	if err := json.Unmarshal(charge, &current); err != nil {
		return Settlement{}, err
	}
	current["status"] = json.RawMessage(`"CONCLUIDA"`)
	encoded, err = json.Marshal([]pixspec.Pix{result.Payment})
	if err != nil {
		return Settlement{}, err
	}
	current["pix"] = encoded
	result.Charge, err = json.Marshal(current)
	return result, err
}

type component struct {
	Amount   string `json:"valor"`
	Mode     int32  `json:"modalidadeAlteracao"`
	Agent    string `json:"modalidadeAgente"`
	Provider string `json:"prestadorDoServicoDeSaque"`
}
