package cob

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

type repositoryStub struct {
	record    Record
	stored    []byte
	revisions map[pixspec.Revisao][]byte
	err       error
	puts      int
}

func (r *repositoryStub) Put(_ context.Context, record Record) ([]byte, error) {
	r.puts++
	r.record = record
	if r.err != nil {
		return nil, r.err
	}
	r.stored = append([]byte(nil), record.Response...)
	r.revisions = map[pixspec.Revisao][]byte{0: append([]byte(nil), record.Response...)}
	return append([]byte(nil), r.stored...), nil
}

func (r *repositoryStub) Get(_ context.Context, _ string, revision *pixspec.Revisao) ([]byte, error) {
	if r.err != nil {
		return nil, r.err
	}
	if r.stored == nil {
		return nil, ErrNotFound
	}
	if revision != nil {
		stored, ok := r.revisions[*revision]
		if !ok {
			return nil, ErrRevisionNotFound
		}
		return append([]byte(nil), stored...), nil
	}
	return append([]byte(nil), r.stored...), nil
}

func (r *repositoryStub) Revise(_ context.Context, _ string, revise ReviseFunc) ([]byte, error) {
	if r.err != nil {
		return nil, r.err
	}
	if r.stored == nil {
		return nil, ErrNotFound
	}
	revision, err := revise(r.stored)
	if err != nil {
		return nil, err
	}
	r.stored = append([]byte(nil), revision.Response...)
	r.revisions[revision.Number] = append([]byte(nil), revision.Response...)
	return append([]byte(nil), r.stored...), nil
}

func (r *repositoryStub) List(_ context.Context, _ ListFilter) (ListPage, error) {
	if r.err != nil {
		return ListPage{}, r.err
	}
	items := make([]json.RawMessage, 0, 1)
	if r.stored != nil {
		items = append(items, append(json.RawMessage(nil), r.stored...))
	}
	return ListPage{Items: items, Total: len(items)}, nil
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

func TestServiceCreateGenerated(t *testing.T) {
	repository := &repositoryStub{}
	service := NewService(repository, time.Now)
	response, err := service.CreateGenerated(t.Context(), validRequest())
	if err != nil {
		t.Fatalf("CreateGenerated() error = %v", err)
	}
	if !txIDPattern.MatchString(response.Txid) || len(response.Txid) != 32 {
		t.Errorf("CreateGenerated().Txid = %q, want 32 alphanumeric characters", response.Txid)
	}
	if repository.record.TxID != response.Txid {
		t.Errorf("CreateGenerated() persisted txid = %q, want %q", repository.record.TxID, response.Txid)
	}
}

func TestServiceCreateGeneratedExhaustsCollisions(t *testing.T) {
	repository := &repositoryStub{err: ErrConflict}
	service := NewService(repository, time.Now)
	_, err := service.CreateGenerated(t.Context(), validRequest())
	if !errors.Is(err, ErrUnavailable) {
		t.Errorf("CreateGenerated() error = %v, want ErrUnavailable", err)
	}
	if repository.puts != 3 {
		t.Errorf("CreateGenerated() attempts = %d, want 3", repository.puts)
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
	repository := &repositoryStub{}
	service := NewService(repository, time.Now)
	txID := "TXID1234567890123456789012"
	if _, err := service.Create(t.Context(), txID, validRequest()); err != nil {
		t.Fatalf("Create(%q) error = %v", txID, err)
	}
	revision := int32(1)
	_, err := service.Get(t.Context(), txID, &revision)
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

func TestServiceRevise(t *testing.T) {
	createdAt := time.Date(2026, time.November, 29, 12, 30, 0, 0, time.UTC)
	revisedAt := createdAt.Add(time.Hour)
	repository := &repositoryStub{}
	now := createdAt
	service := NewService(repository, func() time.Time { return now })
	txID := "TXID1234567890123456789012"
	if _, err := service.Create(t.Context(), txID, validRequest()); err != nil {
		t.Fatalf("Create(%q) error = %v", txID, err)
	}

	now = revisedAt
	amount := "20.00"
	response, err := service.Revise(t.Context(), txID, pixspec.CobRevisada{Valor: &pixspec.CobValor{Original: &amount}})
	if err != nil {
		t.Fatalf("Revise(%q) error = %v", txID, err)
	}
	if response.Valor.Original != amount {
		t.Errorf("Revise(%q).Valor.Original = %q, want %q", txID, response.Valor.Original, amount)
	}
	if response.Revisao == nil || *response.Revisao != 1 {
		t.Errorf("Revise(%q).Revisao = %v, want 1", txID, response.Revisao)
	}

	revision := pixspec.Revisao(0)
	original, err := service.Get(t.Context(), txID, &revision)
	if err != nil {
		t.Fatalf("Get(%q, 0) error = %v", txID, err)
	}
	if original.Valor == nil || original.Valor.Original != "10.00" {
		t.Errorf("Get(%q, 0).Valor.Original = %v, want %q", txID, original.Valor, "10.00")
	}
}

func TestServiceReviseLocationDoesNotIncrementRevision(t *testing.T) {
	repository := &repositoryStub{}
	service := NewService(repository, time.Now)
	txID := "TXID1234567890123456789012"
	if _, err := service.Create(t.Context(), txID, validRequest()); err != nil {
		t.Fatalf("Create(%q) error = %v", txID, err)
	}

	locationID := int64(42)
	response, err := service.Revise(t.Context(), txID, pixspec.CobRevisada{Loc: &pixspec.PayloadLocationCob{Id: &locationID}})
	if err != nil {
		t.Fatalf("Revise(%q) error = %v", txID, err)
	}
	if response.Revisao == nil || *response.Revisao != 0 {
		t.Errorf("Revise(%q).Revisao = %v, want 0", txID, response.Revisao)
	}
	revision := pixspec.Revisao(0)
	stored, err := service.Get(t.Context(), txID, &revision)
	if err != nil {
		t.Fatalf("Get(%q, 0) error = %v", txID, err)
	}
	if stored.Loc == nil || stored.Loc.Id == nil || *stored.Loc.Id != locationID {
		t.Errorf("Get(%q, 0).Loc.Id = %v, want %d", txID, stored.Loc, locationID)
	}
}

func TestServiceReviseRejectsRemovalWithOtherChanges(t *testing.T) {
	status := pixspec.CobRevisadaStatusREMOVIDAPELOUSUARIORECEBEDOR
	amount := "20.00"
	request := pixspec.CobRevisada{Status: &status, Valor: &pixspec.CobValor{Original: &amount}}
	service := NewService(&repositoryStub{}, time.Now)
	_, err := service.Revise(t.Context(), "TXID1234567890123456789012", request)
	if !errors.Is(err, ErrInvalid) {
		t.Errorf("Revise() error = %v, want ErrInvalid", err)
	}
}

func TestServiceReviseRemovesActiveCharge(t *testing.T) {
	repository := &repositoryStub{}
	service := NewService(repository, time.Now)
	txID := "TXID1234567890123456789012"
	if _, err := service.Create(t.Context(), txID, validRequest()); err != nil {
		t.Fatalf("Create(%q) error = %v", txID, err)
	}
	status := pixspec.CobRevisadaStatusREMOVIDAPELOUSUARIORECEBEDOR
	response, err := service.Revise(t.Context(), txID, pixspec.CobRevisada{Status: &status})
	if err != nil {
		t.Fatalf("Revise(%q) error = %v", txID, err)
	}
	if response.Status != pixspec.CobStatusREMOVIDAPELOUSUARIORECEBEDOR {
		t.Errorf("Revise(%q).Status = %q, want %q", txID, response.Status, pixspec.CobStatusREMOVIDAPELOUSUARIORECEBEDOR)
	}
	amount := "20.00"
	_, err = service.Revise(t.Context(), txID, pixspec.CobRevisada{Valor: &pixspec.CobValor{Original: &amount}})
	if !errors.Is(err, ErrInvalid) {
		t.Errorf("Revise(%q) after removal error = %v, want ErrInvalid", txID, err)
	}
}

func TestServiceList(t *testing.T) {
	createdAt := time.Date(2026, time.November, 29, 12, 30, 0, 0, time.UTC)
	repository := &repositoryStub{}
	service := NewService(repository, func() time.Time { return createdAt })
	if _, err := service.Create(t.Context(), "TXID1234567890123456789012", validRequest()); err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	filter := ListFilter{Start: createdAt.Add(-time.Hour), End: createdAt.Add(time.Hour), PageSize: 100}
	response, err := service.List(t.Context(), filter)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(response.Cobs) != 1 {
		t.Errorf("List().Cobs length = %d, want 1", len(response.Cobs))
	}
	if response.Parametros.Paginacao.QuantidadeTotalDeItens != 1 || response.Parametros.Paginacao.QuantidadeDePaginas != 1 {
		t.Errorf("List().Parametros.Paginacao = %+v, want total 1 and pages 1", response.Parametros.Paginacao)
	}
}

func TestServiceListRejectsInvalidFilters(t *testing.T) {
	now := time.Now().UTC()
	cpf := "12345678901"
	cnpj := "12345678000195"
	invalidCPF := "123"
	status := "INVALIDA"
	tests := []struct {
		name   string
		filter ListFilter
	}{
		{name: "period", filter: ListFilter{Start: now, End: now.Add(-time.Second), PageSize: 100}},
		{name: "documents combined", filter: ListFilter{Start: now, End: now, CPF: &cpf, CNPJ: &cnpj, PageSize: 100}},
		{name: "cpf", filter: ListFilter{Start: now, End: now, CPF: &invalidCPF, PageSize: 100}},
		{name: "status", filter: ListFilter{Start: now, End: now, Status: &status, PageSize: 100}},
		{name: "page", filter: ListFilter{Start: now, End: now, Page: -1, PageSize: 100}},
		{name: "page size", filter: ListFilter{Start: now, End: now, PageSize: 1001}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewService(&repositoryStub{}, time.Now)
			_, err := service.List(t.Context(), tt.filter)
			if !errors.Is(err, ErrInvalid) {
				t.Errorf("List(%+v) error = %v, want ErrInvalid", tt.filter, err)
			}
		})
	}
}

func TestServiceListMapsRepositoryFailure(t *testing.T) {
	now := time.Now().UTC()
	service := NewService(&repositoryStub{err: errors.New("database down")}, time.Now)
	_, err := service.List(t.Context(), ListFilter{Start: now, End: now, PageSize: 100})
	if !errors.Is(err, ErrUnavailable) {
		t.Errorf("List() error = %v, want ErrUnavailable", err)
	}
}

func validRequest() pixspec.CobSolicitada {
	request := pixspec.CobSolicitada{Chave: "123e4567-e12b-12d1-a456-426655440000"}
	request.Valor.Original = "10.00"
	return request
}
