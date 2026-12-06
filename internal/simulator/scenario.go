// Package simulator provides explicit local test scenarios and durable job execution.
package simulator

import (
	"errors"
	"time"
	"unicode/utf8"

	"github.com/willianmarquess/psp-simulator/internal/money"
)

var (
	ErrInvalid  = errors.New("invalid simulation configuration")
	ErrNotFound = errors.New("simulation resource not found")
)

// Scenario maps a configurable charge total to a small set of test behaviors.
// Nil payment timings keep settlement manual. Existing charges retain a snapshot.
type Scenario struct {
	ID              int64              `json:"id,omitempty"`
	Name            string             `json:"nome"`
	Amount          string             `json:"valor"`
	PayAfter        *int               `json:"pagamentoAposSegundos,omitempty"`
	PayBeforeExpiry *int               `json:"pagamentoAntesExpirarSegundos,omitempty"`
	RefundMode      string             `json:"devolucaoModo"`
	RefundAfter     int                `json:"devolucaoAposSegundos,omitempty"`
	RefundResult    string             `json:"devolucaoResultado"`
	Spontaneous     *SpontaneousRefund `json:"devolucaoEspontanea,omitempty"`
}

// SpontaneousRefund simulates an external refund without a gateway request.
type SpontaneousRefund struct {
	After  int    `json:"aposSegundos"`
	Amount string `json:"valor"`
	Nature string `json:"natureza"`
}

// Normalize validates and fills defaults without interpreting magic amount codes.
func (s *Scenario) Normalize() error {
	amount, err := money.Parse(s.Amount)
	if err != nil || amount <= 0 || s.Name == "" || utf8.RuneCountInString(s.Name) > 100 || (s.PayAfter != nil && s.PayBeforeExpiry != nil) {
		return ErrInvalid
	}
	for _, seconds := range []*int{s.PayAfter, s.PayBeforeExpiry} {
		if seconds != nil && (*seconds < 0 || *seconds > 604800) {
			return ErrInvalid
		}
	}
	if s.PayBeforeExpiry != nil && *s.PayBeforeExpiry == 0 {
		return ErrInvalid
	}
	if s.RefundMode == "" {
		s.RefundMode = "MANUAL"
	}
	if s.RefundResult == "" {
		s.RefundResult = "DEVOLVIDO"
	}
	if s.RefundMode != "MANUAL" && s.RefundMode != "SINCRONO" && s.RefundMode != "ASSINCRONO" {
		return ErrInvalid
	}
	if s.RefundResult != "DEVOLVIDO" && s.RefundResult != "NAO_REALIZADO" {
		return ErrInvalid
	}
	if s.RefundAfter < 0 || s.RefundAfter > 604800 {
		return ErrInvalid
	}
	if spontaneous := s.Spontaneous; spontaneous != nil {
		if spontaneous.Nature == "" {
			spontaneous.Nature = "ORIGINAL"
		}
		value, err := money.Parse(spontaneous.Amount)
		if err != nil || value <= 0 || spontaneous.After < 0 || spontaneous.After > 604800 || (spontaneous.Nature != "ORIGINAL" && spontaneous.Nature != "RETIRADA") {
			return ErrInvalid
		}
	}
	return nil
}

// Job is a persisted, leased unit of simulator work.
type Job struct {
	Reference string    `json:"referencia"`
	ID        int64     `json:"id"`
	Receiver  string    `json:"-"`
	Kind      string    `json:"tipo"`
	Data      []byte    `json:"-"`
	Due       time.Time `json:"executarEm"`
	Attempts  int       `json:"tentativas"`
	Status    string    `json:"status"`
	Error     string    `json:"erro,omitempty"`
}
