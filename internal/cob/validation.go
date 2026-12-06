package cob

import (
	"encoding/json"
	"fmt"
	"unicode/utf8"

	"github.com/willianmarquess/psp-simulator/internal/money"
)

type withdrawal struct {
	Amount   string `json:"valor"`
	Mode     int32  `json:"modalidadeAlteracao"`
	Agent    string `json:"modalidadeAgente"`
	Provider string `json:"prestadorDoServicoDeSaque"`
}

// validateDocument checks cross-field invariants on the complete, merged charge.
func validateDocument(data []byte) error {
	var document struct {
		Info []struct {
			Name  string `json:"nome"`
			Value string `json:"valor"`
		} `json:"infoAdicionais"`
		Calendar struct {
			Expiration int32 `json:"expiracao"`
		} `json:"calendario"`
		Debtor *struct {
			CPF  string `json:"cpf"`
			CNPJ string `json:"cnpj"`
			Name string `json:"nome"`
		} `json:"devedor"`
		Amount struct {
			Original   string `json:"original"`
			Mode       int32  `json:"modalidadeAlteracao"`
			Withdrawal *struct {
				Cash   *withdrawal `json:"saque"`
				Change *withdrawal `json:"troco"`
			} `json:"retirada"`
		} `json:"valor"`
	}
	if err := json.Unmarshal(data, &document); err != nil {
		return fmt.Errorf("%w: invalid charge document", ErrInvalid)
	}
	if document.Calendar.Expiration <= 0 {
		return fmt.Errorf("%w: expiration must be positive", ErrInvalid)
	}
	if len(document.Info) > 50 {
		return fmt.Errorf("%w: too many additional fields", ErrInvalid)
	}
	for _, field := range document.Info {
		if utf8.RuneCountInString(field.Name) > 50 || utf8.RuneCountInString(field.Value) > 200 {
			return fmt.Errorf("%w: additional field exceeds length limit", ErrInvalid)
		}
	}
	if d := document.Debtor; d != nil {
		if d.Name == "" || (d.CPF == "") == (d.CNPJ == "") || (d.CPF != "" && !cpfPattern.MatchString(d.CPF)) || (d.CNPJ != "" && !cnpjPattern.MatchString(d.CNPJ)) {
			return fmt.Errorf("%w: invalid debtor", ErrInvalid)
		}
	}
	original, err := money.Parse(document.Amount.Original)
	if err != nil || document.Amount.Mode < 0 || document.Amount.Mode > 1 {
		return fmt.Errorf("%w: invalid amount", ErrInvalid)
	}
	retirada := document.Amount.Withdrawal
	if retirada == nil {
		if original == 0 && document.Amount.Mode == 0 {
			return fmt.Errorf("%w: fixed charge must be positive", ErrInvalid)
		}
		return nil
	}
	if (retirada.Cash == nil) == (retirada.Change == nil) || document.Amount.Mode != 0 {
		return fmt.Errorf("%w: withdrawal requires exactly one group and fixed original amount", ErrInvalid)
	}
	item := retirada.Cash
	if item != nil && original != 0 {
		return fmt.Errorf("%w: cash withdrawal requires zero original amount", ErrInvalid)
	}
	if retirada.Change != nil {
		item = retirada.Change
		if original == 0 || (item.Agent != "AGTEC" && item.Agent != "AGTOT") {
			return fmt.Errorf("%w: invalid change purchase or agent", ErrInvalid)
		}
	}
	amount, err := money.Parse(item.Amount)
	if err != nil || item.Mode < 0 || item.Mode > 1 || (amount == 0 && item.Mode == 0) {
		return fmt.Errorf("%w: invalid withdrawal amount", ErrInvalid)
	}
	if item.Agent != "AGTEC" && item.Agent != "AGTOT" && item.Agent != "AGFSS" && item.Agent != "AGPSS" {
		return fmt.Errorf("%w: invalid withdrawal agent", ErrInvalid)
	}
	if !providerPattern.MatchString(item.Provider) {
		return fmt.Errorf("%w: invalid withdrawal provider", ErrInvalid)
	}
	return nil
}
