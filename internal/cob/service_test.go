package cob

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

type repositoryStub struct {
	record Record
	stored []byte
	err    error
}

func (r *repositoryStub) Put(_ context.Context, record Record) ([]byte, error) {
	r.record = record
	if r.err != nil {
		return nil, r.err
	}
	r.stored = append([]byte(nil), record.Response...)
	return append([]byte(nil), r.stored...), nil
}

func (r *repositoryStub) Get(_ context.Context, _ string) ([]byte, error) {
	if r.err != nil {
		return nil, r.err
	}
	if r.stored == nil {
		return nil, ErrNotFound
	}
	return append([]byte(nil), r.stored...), nil
}

func TestServiceCreate(t *testing.T) {
	createdAt := time.Date(2026, time.November, 29, 12, 30, 0, 0, time.UTC)
	repository := &repositoryStub{}
	service := NewService(repository, func() time.Time { return createdAt })
	request := validRequest()

	response, err := service.Create(t.Context(), "TXID1234567890123456789012", request)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if response.Txid != "TXID1234567890123456789012" {
		t.Errorf("Create().Txid = %q, want %q", response.Txid, "TXID1234567890123456789012")
	}
	if response.Status != pixspec.CobStatusATIVA {
		t.Errorf("Create().Status = %q, want %q", response.Status, pixspec.CobStatusATIVA)
	}
	if response.Calendario.Criacao != createdAt {
		t.Errorf("Create().Calendario.Criacao = %v, want %v", response.Calendario.Criacao, createdAt)
	}
	if response.Calendario.Expiracao != 86400 {
		t.Errorf("Create().Calendario.Expiracao = %d, want %d", response.Calendario.Expiracao, 86400)
	}
	if len(repository.record.Response) == 0 || bytes.Equal(repository.record.RequestHash[:], make([]byte, 32)) {
		t.Error("Create() did not persist the response and request hash")
	}
}

func TestServiceCreateRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name   string
		txID   string
		mutate func(*pixspec.CobSolicitada)
	}{
		{name: "txid", txID: "short"},
		{name: "chave", txID: "TXID1234567890123456789012", mutate: func(request *pixspec.CobSolicitada) { request.Chave = "" }},
		{name: "amount", txID: "TXID1234567890123456789012", mutate: func(request *pixspec.CobSolicitada) { request.Valor.Original = "10" }},
		{name: "mode", txID: "TXID1234567890123456789012", mutate: func(request *pixspec.CobSolicitada) { mode := int32(2); request.Valor.ModalidadeAlteracao = &mode }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := validRequest()
			if tt.mutate != nil {
				tt.mutate(&request)
			}
			service := NewService(&repositoryStub{}, time.Now)
			_, err := service.Create(t.Context(), tt.txID, request)
			if !errors.Is(err, ErrInvalid) {
				t.Errorf("Create(%q) error = %v, want ErrInvalid", tt.txID, err)
			}
		})
	}
}

func TestServiceCreateMapsRepositoryFailure(t *testing.T) {
	service := NewService(&repositoryStub{err: errors.New("database down")}, time.Now)
	_, err := service.Create(t.Context(), "TXID1234567890123456789012", validRequest())
	if !errors.Is(err, ErrUnavailable) {
		t.Errorf("Create() error = %v, want ErrUnavailable", err)
	}
}

func TestServiceGet(t *testing.T) {
	createdAt := time.Date(2026, time.November, 29, 12, 30, 0, 0, time.UTC)
	repository := &repositoryStub{}
	service := NewService(repository, func() time.Time { return createdAt })
	txID := "TXID1234567890123456789012"
	if _, err := service.Create(t.Context(), txID, validRequest()); err != nil {
		t.Fatalf("Create(%q) error = %v", txID, err)
	}

	response, err := service.Get(t.Context(), txID, nil)
	if err != nil {
		t.Fatalf("Get(%q, nil) error = %v", txID, err)
	}
	if response.Txid == nil || *response.Txid != txID {
		t.Errorf("Get(%q, nil).Txid = %v, want %q", txID, response.Txid, txID)
	}
	if response.Revisao == nil || *response.Revisao != 0 {
		t.Errorf("Get(%q, nil).Revisao = %v, want 0", txID, response.Revisao)
	}
}

func TestServiceGetRejectsUnknownRevision(t *testing.T) {
	service := NewService(&repositoryStub{}, time.Now)
	revision := int32(1)
	_, err := service.Get(t.Context(), "TXID1234567890123456789012", &revision)
	if !errors.Is(err, ErrRevisionNotFound) {
		t.Errorf("Get() error = %v, want ErrRevisionNotFound", err)
	}
}

func TestServiceGetMapsRepositoryErrors(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want error
	}{
		{name: "not found", err: ErrNotFound, want: ErrNotFound},
		{name: "unavailable", err: errors.New("database down"), want: ErrUnavailable},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewService(&repositoryStub{err: tt.err}, time.Now)
			_, err := service.Get(t.Context(), "TXID1234567890123456789012", nil)
			if !errors.Is(err, tt.want) {
				t.Errorf("Get() error = %v, want %v", err, tt.want)
			}
		})
	}
}

func validRequest() pixspec.CobSolicitada {
	request := pixspec.CobSolicitada{Chave: "123e4567-e12b-12d1-a456-426655440000"}
	request.Valor.Original = "10.00"
	return request
}
