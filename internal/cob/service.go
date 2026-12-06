package cob

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/willianmarquess/psp-simulator/internal/identity"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

var (
	ErrConflict         = errors.New("charge conflicts with existing txid")
	ErrInvalid          = errors.New("invalid charge")
	ErrNotFound         = errors.New("charge not found")
	ErrRevisionNotFound = errors.New("charge revision not found")
	ErrUnavailable      = errors.New("charge repository unavailable")
	txIDPattern         = regexp.MustCompile(`^[a-zA-Z0-9]{26,35}$`)
	amountPattern       = regexp.MustCompile(`^\d{1,10}\.\d{2}$`)
	cpfPattern          = regexp.MustCompile(`^\d{11}$`)
	cnpjPattern         = regexp.MustCompile(`^[0-9A-Z]{14}$`)
	providerPattern     = regexp.MustCompile(`^[0-9A-Z]{8}$`)
)

type Record struct {
	TxID        string
	RequestHash [sha256.Size]byte
	Response    []byte
	CreatedAt   time.Time
}

type Revision struct {
	Number       pixspec.Revisao
	Response     []byte
	RevisedAt    time.Time
	StoreHistory bool
}

type ReviseFunc func([]byte) (Revision, error)

type ListFilter struct {
	Start           time.Time
	End             time.Time
	CPF             *string
	CNPJ            *string
	LocationPresent *bool
	Status          *string
	Page            int32
	PageSize        int32
}

type ListPage struct {
	Items []json.RawMessage
	Total int
}

type Repository interface {
	Put(context.Context, Record) ([]byte, error)
	Get(context.Context, string, *pixspec.Revisao) ([]byte, error)
	Revise(context.Context, string, ReviseFunc) ([]byte, error)
	List(context.Context, ListFilter) (ListPage, error)
}

type Service struct {
	repository Repository
	now        func() time.Time
}

func NewService(repository Repository, now func() time.Time) *Service {
	return &Service{repository: repository, now: now}
}

func (s *Service) Create(ctx context.Context, txID string, request pixspec.CobSolicitada) (pixspec.CobGerada, error) {
	if client, ok := identity.FromContext(ctx); ok && !client.Owns(request.Chave) {
		return pixspec.CobGerada{}, fmt.Errorf("%w: key does not belong to receiver", ErrInvalid)
	}
	if err := normalizeAndValidate(txID, &request); err != nil {
		return pixspec.CobGerada{}, err
	}

	requestJSON, err := json.Marshal(request)
	if err != nil {
		return pixspec.CobGerada{}, fmt.Errorf("marshal charge request: %w", err)
	}
	if err := validateDocument(requestJSON); err != nil {
		return pixspec.CobGerada{}, err
	}
	createdAt := s.now().UTC()
	responseJSON, err := buildResponse(requestJSON, txID, createdAt)
	if err != nil {
		return pixspec.CobGerada{}, err
	}

	stored, err := s.repository.Put(ctx, Record{
		TxID:        txID,
		RequestHash: sha256.Sum256(requestJSON),
		Response:    responseJSON,
		CreatedAt:   createdAt,
	})
	if err != nil {
		if errors.Is(err, ErrConflict) || errors.Is(err, ErrInvalid) {
			return pixspec.CobGerada{}, err
		}
		return pixspec.CobGerada{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}

	var response pixspec.CobGerada
	if err := json.Unmarshal(stored, &response); err != nil {
		return pixspec.CobGerada{}, fmt.Errorf("decode stored charge: %w", err)
	}
	return response, nil
}

func (s *Service) CreateGenerated(ctx context.Context, request pixspec.CobSolicitada) (pixspec.CobGerada, error) {
	for range 3 {
		txID, err := generateTxID()
		if err != nil {
			return pixspec.CobGerada{}, fmt.Errorf("%w: generate txid: %v", ErrUnavailable, err)
		}
		response, err := s.Create(ctx, txID, request)
		if !errors.Is(err, ErrConflict) {
			return response, err
		}
	}
	return pixspec.CobGerada{}, fmt.Errorf("%w: generated txid collisions", ErrUnavailable)
}

func (s *Service) Get(ctx context.Context, txID string, revision *pixspec.Revisao) (pixspec.CobCompleta, error) {
	if !txIDPattern.MatchString(txID) {
		return pixspec.CobCompleta{}, ErrNotFound
	}
	stored, err := s.repository.Get(ctx, txID, revision)
	if err != nil {
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrRevisionNotFound) {
			return pixspec.CobCompleta{}, err
		}
		return pixspec.CobCompleta{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}

	var response pixspec.CobCompleta
	if err := json.Unmarshal(stored, &response); err != nil {
		return pixspec.CobCompleta{}, fmt.Errorf("decode stored charge: %w", err)
	}
	return response, nil
}

func (s *Service) Revise(ctx context.Context, txID string, request pixspec.CobRevisada) (pixspec.CobGerada, error) {
	if client, ok := identity.FromContext(ctx); ok && request.Chave != nil && !client.Owns(*request.Chave) {
		return pixspec.CobGerada{}, fmt.Errorf("%w: key does not belong to receiver", ErrInvalid)
	}
	if !txIDPattern.MatchString(txID) {
		return pixspec.CobGerada{}, ErrNotFound
	}
	if err := validateRevision(request); err != nil {
		return pixspec.CobGerada{}, err
	}
	requestJSON, err := json.Marshal(request)
	if err != nil {
		return pixspec.CobGerada{}, fmt.Errorf("marshal charge revision: %w", err)
	}

	stored, err := s.repository.Revise(ctx, txID, func(current []byte) (Revision, error) {
		return buildRevision(current, requestJSON, s.now().UTC())
	})
	if err != nil {
		if errors.Is(err, ErrNotFound) || errors.Is(err, ErrInvalid) {
			return pixspec.CobGerada{}, err
		}
		return pixspec.CobGerada{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}

	var response pixspec.CobGerada
	if err := json.Unmarshal(stored, &response); err != nil {
		return pixspec.CobGerada{}, fmt.Errorf("decode revised charge: %w", err)
	}
	return response, nil
}

func (s *Service) List(ctx context.Context, filter ListFilter) (pixspec.CobsConsultadas, error) {
	if err := validateListFilter(filter); err != nil {
		return pixspec.CobsConsultadas{}, err
	}
	page, err := s.repository.List(ctx, filter)
	if err != nil {
		return pixspec.CobsConsultadas{}, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	pageCount := 1
	if page.Total > 0 {
		pageCount = (page.Total + int(filter.PageSize) - 1) / int(filter.PageSize)
	}
	payload := struct {
		Cobs       []json.RawMessage             `json:"cobs"`
		Parametros pixspec.ParametrosConsultaCob `json:"parametros"`
	}{
		Cobs: page.Items,
		Parametros: pixspec.ParametrosConsultaCob{
			Cnpj:             filter.CNPJ,
			Cpf:              filter.CPF,
			Fim:              filter.End,
			Inicio:           filter.Start,
			LocationPresente: filter.LocationPresent,
			Paginacao: pixspec.Paginacao{
				ItensPorPagina:         int(filter.PageSize),
				PaginaAtual:            int(filter.Page),
				QuantidadeDePaginas:    pageCount,
				QuantidadeTotalDeItens: page.Total,
			},
			Status: filter.Status,
		},
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return pixspec.CobsConsultadas{}, fmt.Errorf("marshal charge list: %w", err)
	}
	var response pixspec.CobsConsultadas
	if err := json.Unmarshal(encoded, &response); err != nil {
		return pixspec.CobsConsultadas{}, fmt.Errorf("decode charge list: %w", err)
	}
	return response, nil
}

func validateListFilter(filter ListFilter) error {
	if filter.Start.IsZero() || filter.End.IsZero() || filter.End.Before(filter.Start) {
		return fmt.Errorf("%w: invalid creation period", ErrInvalid)
	}
	if filter.CPF != nil && filter.CNPJ != nil {
		return fmt.Errorf("%w: cpf and cnpj cannot be combined", ErrInvalid)
	}
	if filter.CPF != nil && !cpfPattern.MatchString(*filter.CPF) {
		return fmt.Errorf("%w: cpf must contain 11 digits", ErrInvalid)
	}
	if filter.CNPJ != nil && !cnpjPattern.MatchString(*filter.CNPJ) {
		return fmt.Errorf("%w: cnpj must contain 14 alphanumeric characters", ErrInvalid)
	}
	if filter.Status != nil && !pixspec.CobStatus(*filter.Status).Valid() {
		return fmt.Errorf("%w: unsupported charge status", ErrInvalid)
	}
	if filter.Page < 0 || filter.PageSize < 1 || filter.PageSize > 1000 {
		return fmt.Errorf("%w: invalid pagination", ErrInvalid)
	}
	return nil
}

func validateRevision(request pixspec.CobRevisada) error {
	if request.Calendario == nil && request.Chave == nil && request.Devedor == nil && request.InfoAdicionais == nil && request.Loc == nil && request.SolicitacaoPagador == nil && request.Status == nil && request.Valor == nil {
		return fmt.Errorf("%w: revision must change at least one field", ErrInvalid)
	}
	if request.Status != nil {
		if *request.Status != pixspec.CobRevisadaStatusREMOVIDAPELOUSUARIORECEBEDOR {
			return fmt.Errorf("%w: unsupported charge status", ErrInvalid)
		}
		if request.Calendario != nil || request.Chave != nil || request.Devedor != nil || request.InfoAdicionais != nil || request.Loc != nil || request.SolicitacaoPagador != nil || request.Valor != nil {
			return fmt.Errorf("%w: removal cannot include other changes", ErrInvalid)
		}
	}
	if request.Calendario != nil && request.Calendario.Expiracao != nil && *request.Calendario.Expiracao <= 0 {
		return fmt.Errorf("%w: calendario.expiracao must be greater than zero", ErrInvalid)
	}
	if request.Chave != nil && (*request.Chave == "" || len(*request.Chave) > 77) {
		return fmt.Errorf("%w: chave must contain 1 to 77 characters", ErrInvalid)
	}
	if request.Valor != nil {
		if request.Valor.Original != nil && !amountPattern.MatchString(*request.Valor.Original) {
			return fmt.Errorf("%w: valor.original must contain up to 10 digits and 2 decimal places", ErrInvalid)
		}
		if request.Valor.ModalidadeAlteracao != nil {
			mode := *request.Valor.ModalidadeAlteracao
			if mode < 0 || mode > 1 {
				return fmt.Errorf("%w: valor.modalidadeAlteracao must be 0 or 1", ErrInvalid)
			}
		}
	}
	return nil
}

func buildRevision(currentJSON, requestJSON []byte, revisedAt time.Time) (Revision, error) {
	var current map[string]any
	if err := json.Unmarshal(currentJSON, &current); err != nil {
		return Revision{}, fmt.Errorf("decode current charge: %w", err)
	}
	if current["status"] != string(pixspec.CobStatusATIVA) {
		return Revision{}, fmt.Errorf("%w: only active charges can be revised", ErrInvalid)
	}
	var patch map[string]any
	if err := json.Unmarshal(requestJSON, &patch); err != nil {
		return Revision{}, fmt.Errorf("decode charge revision: %w", err)
	}

	before, err := json.Marshal(withoutLocation(current))
	if err != nil {
		return Revision{}, fmt.Errorf("marshal current charge comparison: %w", err)
	}
	mergeMaps(current, patch)
	complete, err := json.Marshal(current)
	if err != nil {
		return Revision{}, fmt.Errorf("marshal merged charge: %w", err)
	}
	if err := validateDocument(complete); err != nil {
		return Revision{}, err
	}
	if location, ok := current["loc"].(map[string]any); ok {
		location["tipoCob"] = string(pixspec.CobGeradaLocTipoCobCob)
		if _, exists := location["criacao"]; !exists {
			location["criacao"] = revisedAt.Format(time.RFC3339Nano)
		}
	}
	after, err := json.Marshal(withoutLocation(current))
	if err != nil {
		return Revision{}, fmt.Errorf("marshal revised charge comparison: %w", err)
	}
	number, err := revisionNumber(current["revisao"])
	if err != nil {
		return Revision{}, err
	}
	storeHistory := !bytes.Equal(before, after)
	if storeHistory {
		number++
		current["revisao"] = number
	}

	response, err := json.Marshal(current)
	if err != nil {
		return Revision{}, fmt.Errorf("marshal revised charge: %w", err)
	}
	return Revision{Number: number, Response: response, RevisedAt: revisedAt, StoreHistory: storeHistory}, nil
}

func mergeMaps(target, patch map[string]any) {
	for key, value := range patch {
		patchMap, patchIsMap := value.(map[string]any)
		targetMap, targetIsMap := target[key].(map[string]any)
		if patchIsMap && targetIsMap && key != "devedor" && key != "retirada" {
			mergeMaps(targetMap, patchMap)
			continue
		}
		target[key] = value
	}
}

func withoutLocation(source map[string]any) map[string]any {
	copy := make(map[string]any, len(source))
	for key, value := range source {
		if key != "loc" && key != "location" {
			copy[key] = value
		}
	}
	return copy
}

func revisionNumber(value any) (pixspec.Revisao, error) {
	number, ok := value.(float64)
	if !ok || number < 0 || number > float64(^uint32(0)>>1) {
		return 0, fmt.Errorf("decode charge revision number")
	}
	return pixspec.Revisao(number), nil
}

func generateTxID() (string, error) {
	var value [16]byte
	if _, err := rand.Read(value[:]); err != nil {
		return "", err
	}
	return hex.EncodeToString(value[:]), nil
}

func normalizeAndValidate(txID string, request *pixspec.CobSolicitada) error {
	if !txIDPattern.MatchString(txID) {
		return fmt.Errorf("%w: txid must contain 26 to 35 alphanumeric characters", ErrInvalid)
	}
	if request.Chave == "" || len(request.Chave) > 77 {
		return fmt.Errorf("%w: chave must contain 1 to 77 characters", ErrInvalid)
	}
	if !amountPattern.MatchString(request.Valor.Original) {
		return fmt.Errorf("%w: valor.original must contain up to 10 digits and 2 decimal places", ErrInvalid)
	}
	if request.Calendario.Expiracao == nil {
		expiration := int32(86400)
		request.Calendario.Expiracao = &expiration
	}
	if request.Valor.ModalidadeAlteracao == nil {
		mode := int32(0)
		request.Valor.ModalidadeAlteracao = &mode
	}
	if mode := *request.Valor.ModalidadeAlteracao; mode < 0 || mode > 1 {
		return fmt.Errorf("%w: valor.modalidadeAlteracao must be 0 or 1", ErrInvalid)
	}
	return nil
}

func buildResponse(requestJSON []byte, txID string, createdAt time.Time) ([]byte, error) {
	var response map[string]any
	if err := json.Unmarshal(requestJSON, &response); err != nil {
		return nil, fmt.Errorf("decode charge request: %w", err)
	}

	calendar, ok := response["calendario"].(map[string]any)
	if !ok {
		return nil, fmt.Errorf("%w: calendario must be an object", ErrInvalid)
	}
	calendar["criacao"] = createdAt.Format(time.RFC3339Nano)
	response["txid"] = txID
	response["revisao"] = 0
	response["status"] = string(pixspec.CobStatusATIVA)

	if location, ok := response["loc"].(map[string]any); ok {
		location["txid"] = txID
		location["tipoCob"] = "cob"
		location["criacao"] = createdAt.Format(time.RFC3339Nano)
	}

	encoded, err := json.Marshal(response)
	if err != nil {
		return nil, fmt.Errorf("marshal generated charge: %w", err)
	}
	return encoded, nil
}
