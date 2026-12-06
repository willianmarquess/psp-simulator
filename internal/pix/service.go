// Package pix implements received Pix and refund rules for the local simulator.
package pix

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"
	"unicode/utf8"

	"github.com/willianmarquess/psp-simulator/internal/identity"
	"github.com/willianmarquess/psp-simulator/internal/money"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

var (
	ErrInvalid        = errors.New("invalid Pix operation")
	ErrNotFound       = errors.New("Pix not found")
	ErrRefundNotFound = errors.New("refund not found")
	ErrUnavailable    = errors.New("Pix repository unavailable")
	e2ePattern        = regexp.MustCompile(`^[a-zA-Z0-9]{32}$`)
	idPattern         = regexp.MustCompile(`^[a-zA-Z0-9]{1,35}$`)
	cpfPattern        = regexp.MustCompile(`^[0-9]{11}$`)
	cnpjPattern       = regexp.MustCompile(`^[0-9A-Z]{14}$`)
)

// Receipt is a simulator command representing an external settlement event.
type Receipt struct {
	EndToEndID string     `json:"endToEndId"`
	TxID       string     `json:"txid,omitempty"`
	Key        string     `json:"chave,omitempty"`
	Amount     string     `json:"valor"`
	Withdrawal *string    `json:"retirada,omitempty"`
	PayerCPF   string     `json:"cpf,omitempty"`
	PayerCNPJ  string     `json:"cnpj,omitempty"`
	Time       *time.Time `json:"horario,omitempty"`
}

// Filter contains validated received-payment query parameters.
type Filter struct {
	Parameters pixspec.ParametrosConsultaPix
}

// Repository provides atomic settlement and refund reservation operations.
type Repository interface {
	Receive(context.Context, Receipt, [32]byte, time.Time) (pixspec.Pix, error)
	Get(context.Context, string) (pixspec.Pix, error)
	List(context.Context, Filter) (pixspec.PixConsultados, error)
	Refund(context.Context, string, string, pixspec.DevolucaoSolicitada, time.Time) (pixspec.Devolucao, error)
	GetRefund(context.Context, string, string) (pixspec.Devolucao, error)
	CompleteRefund(context.Context, string, string, string, time.Time) (pixspec.Devolucao, error)
}

// Service validates commands before delegating atomic changes to the repository.
type Service struct {
	repository Repository
	now        func() time.Time
}

// NewService constructs a service with an injectable clock.
func NewService(repository Repository, now func() time.Time) *Service {
	return &Service{repository: repository, now: now}
}

// Receive processes an external settlement command with persistent deduplication.
func (s *Service) Receive(ctx context.Context, request Receipt) (pixspec.Pix, error) {
	client, ok := identity.FromContext(ctx)
	if !ok || len(client.Keys) == 0 {
		return pixspec.Pix{}, ErrInvalid
	}
	if request.Key == "" {
		request.Key = client.Keys[0]
	}
	amount, err := money.Parse(request.Amount)
	if err != nil || amount == 0 || !e2ePattern.MatchString(request.EndToEndID) || !client.Owns(request.Key) || (request.TxID != "" && (len(request.TxID) < 26 || !idPattern.MatchString(request.TxID))) || (request.PayerCPF != "" && !cpfPattern.MatchString(request.PayerCPF)) || (request.PayerCNPJ != "" && !cnpjPattern.MatchString(request.PayerCNPJ)) || (request.PayerCPF != "" && request.PayerCNPJ != "") {
		return pixspec.Pix{}, ErrInvalid
	}
	now := s.now().UTC()
	if request.Time != nil && (request.Time.IsZero() || request.Time.After(now)) {
		return pixspec.Pix{}, ErrInvalid
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		return pixspec.Pix{}, err
	}
	result, err := s.repository.Receive(ctx, request, sha256.Sum256(encoded), now)
	return result, repositoryError(err)
}

// Get queries a received Pix belonging to the authenticated receiver.
func (s *Service) Get(ctx context.Context, id string) (pixspec.Pix, error) {
	if !e2ePattern.MatchString(id) {
		return pixspec.Pix{}, ErrNotFound
	}
	result, err := s.repository.Get(ctx, id)
	return result, repositoryError(err)
}

// List returns a page of received Pix according to official filters.
func (s *Service) List(ctx context.Context, filter Filter) (pixspec.PixConsultados, error) {
	p := filter.Parameters
	if p.Inicio.IsZero() || p.Fim.IsZero() || p.Fim.Before(p.Inicio) || p.Paginacao.PaginaAtual < 0 || p.Paginacao.ItensPorPagina < 1 || p.Paginacao.ItensPorPagina > 1000 || (p.Cpf != nil && p.Cnpj != nil) || (p.Cpf != nil && !cpfPattern.MatchString(*p.Cpf)) || (p.Cnpj != nil && !cnpjPattern.MatchString(*p.Cnpj)) || (p.Txid != nil && !idPattern.MatchString(*p.Txid)) {
		return pixspec.PixConsultados{}, ErrInvalid
	}
	result, err := s.repository.List(ctx, filter)
	return result, repositoryError(err)
}

// Refund requests a refund, reserving the corresponding original/withdrawal funds.
func (s *Service) Refund(ctx context.Context, e2e, id string, request pixspec.DevolucaoSolicitada) (pixspec.Devolucao, error) {
	amount, err := money.Parse(request.Valor)
	if err != nil || amount == 0 || !e2ePattern.MatchString(e2e) || !idPattern.MatchString(id) || (request.Descricao != nil && utf8.RuneCountInString(*request.Descricao) > 140) {
		return pixspec.Devolucao{}, ErrInvalid
	}
	if request.Natureza == nil {
		nature := pixspec.DevolucaoSolicitadaNatureza("ORIGINAL")
		request.Natureza = &nature
	}
	if *request.Natureza != "ORIGINAL" && *request.Natureza != "RETIRADA" {
		return pixspec.Devolucao{}, ErrInvalid
	}
	result, err := s.repository.Refund(ctx, e2e, id, request, s.now().UTC())
	return result, repositoryError(err)
}

// GetRefund queries a refund belonging to a received Pix.
func (s *Service) GetRefund(ctx context.Context, e2e, id string) (pixspec.Devolucao, error) {
	if !e2ePattern.MatchString(e2e) || !idPattern.MatchString(id) {
		return pixspec.Devolucao{}, ErrRefundNotFound
	}
	result, err := s.repository.GetRefund(ctx, e2e, id)
	return result, repositoryError(err)
}

// CompleteRefund deterministically simulates the external refund outcome.
func (s *Service) CompleteRefund(ctx context.Context, e2e, id, status string) (pixspec.Devolucao, error) {
	if !e2ePattern.MatchString(e2e) || !idPattern.MatchString(id) || (status != "DEVOLVIDO" && status != "NAO_REALIZADO") {
		return pixspec.Devolucao{}, ErrInvalid
	}
	result, err := s.repository.CompleteRefund(ctx, e2e, id, status, s.now().UTC())
	return result, repositoryError(err)
}

func repositoryError(err error) error {
	if err == nil || errors.Is(err, ErrInvalid) || errors.Is(err, ErrNotFound) || errors.Is(err, ErrRefundNotFound) {
		return err
	}
	return fmt.Errorf("%w: %v", ErrUnavailable, err)
}
