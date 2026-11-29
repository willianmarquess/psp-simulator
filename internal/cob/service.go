package cob

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"time"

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
)

type Record struct {
	TxID        string
	RequestHash [sha256.Size]byte
	Response    []byte
	CreatedAt   time.Time
}

type Repository interface {
	Put(context.Context, Record) ([]byte, error)
	Get(context.Context, string) ([]byte, error)
}

type Service struct {
	repository Repository
	now        func() time.Time
}

func NewService(repository Repository, now func() time.Time) *Service {
	return &Service{repository: repository, now: now}
}

func (s *Service) Create(ctx context.Context, txID string, request pixspec.CobSolicitada) (pixspec.CobGerada, error) {
	if err := normalizeAndValidate(txID, &request); err != nil {
		return pixspec.CobGerada{}, err
	}

	requestJSON, err := json.Marshal(request)
	if err != nil {
		return pixspec.CobGerada{}, fmt.Errorf("marshal charge request: %w", err)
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
		if errors.Is(err, ErrConflict) {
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

func (s *Service) Get(ctx context.Context, txID string, revision *pixspec.Revisao) (pixspec.CobCompleta, error) {
	if !txIDPattern.MatchString(txID) {
		return pixspec.CobCompleta{}, ErrNotFound
	}
	if revision != nil && *revision != 0 {
		return pixspec.CobCompleta{}, ErrRevisionNotFound
	}

	stored, err := s.repository.Get(ctx, txID)
	if err != nil {
		if errors.Is(err, ErrNotFound) {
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
