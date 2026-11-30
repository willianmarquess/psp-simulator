package postgres

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/willianmarquess/psp-simulator/internal/cob"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

type cobRepository struct {
	pool *pgxpool.Pool
}

var _ cob.Repository = (*cobRepository)(nil)

func NewCobRepository(pool *pgxpool.Pool) *cobRepository {
	return &cobRepository{pool: pool}
}

func (r *cobRepository) Put(ctx context.Context, record cob.Record) ([]byte, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin charge transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(context.Background())
	}()

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", record.TxID); err != nil {
		return nil, fmt.Errorf("lock charge: %w", err)
	}

	var storedHash []byte
	var storedResponse []byte
	err = tx.QueryRow(ctx, "SELECT request_hash, response FROM cob WHERE txid = $1", record.TxID).Scan(&storedHash, &storedResponse)
	if err == nil {
		if !bytes.Equal(storedHash, record.RequestHash[:]) {
			return nil, cob.ErrConflict
		}
		if err := tx.Commit(ctx); err != nil {
			return nil, fmt.Errorf("commit charge lookup: %w", err)
		}
		return storedResponse, nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("query charge: %w", err)
	}

	_, err = tx.Exec(ctx, "INSERT INTO cob (txid, request_hash, response, created_at) VALUES ($1, $2, $3, $4)", record.TxID, record.RequestHash[:], record.Response, record.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert charge: %w", err)
	}
	_, err = tx.Exec(ctx, "INSERT INTO cob_revision (txid, revision, response, revised_at) VALUES ($1, 0, $2, $3)", record.TxID, record.Response, record.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("insert initial charge revision: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit charge creation: %w", err)
	}
	return append([]byte(nil), record.Response...), nil
}

func (r *cobRepository) Get(ctx context.Context, txID string, revision *pixspec.Revisao) ([]byte, error) {
	var response []byte
	if revision == nil {
		if err := r.pool.QueryRow(ctx, "SELECT response FROM cob WHERE txid = $1", txID).Scan(&response); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, cob.ErrNotFound
			}
			return nil, fmt.Errorf("query charge: %w", err)
		}
		return response, nil
	}

	if err := r.pool.QueryRow(ctx, "SELECT response FROM cob_revision WHERE txid = $1 AND revision = $2", txID, *revision).Scan(&response); err == nil {
		return response, nil
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, fmt.Errorf("query charge revision: %w", err)
	}
	var exists bool
	if err := r.pool.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM cob WHERE txid = $1)", txID).Scan(&exists); err != nil {
		return nil, fmt.Errorf("check charge existence: %w", err)
	}
	if !exists {
		return nil, cob.ErrNotFound
	}
	return nil, cob.ErrRevisionNotFound
}

func (r *cobRepository) Revise(ctx context.Context, txID string, revise cob.ReviseFunc) ([]byte, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, fmt.Errorf("begin charge revision transaction: %w", err)
	}
	defer func() {
		_ = tx.Rollback(context.Background())
	}()

	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1, 0))", txID); err != nil {
		return nil, fmt.Errorf("lock charge revision: %w", err)
	}
	var current []byte
	if err := tx.QueryRow(ctx, "SELECT response FROM cob WHERE txid = $1", txID).Scan(&current); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, cob.ErrNotFound
		}
		return nil, fmt.Errorf("query charge for revision: %w", err)
	}
	revision, err := revise(current)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, "UPDATE cob SET response = $2 WHERE txid = $1", txID, revision.Response); err != nil {
		return nil, fmt.Errorf("update charge: %w", err)
	}
	if revision.StoreHistory {
		if _, err := tx.Exec(ctx, "INSERT INTO cob_revision (txid, revision, response, revised_at) VALUES ($1, $2, $3, $4)", txID, revision.Number, revision.Response, revision.RevisedAt); err != nil {
			return nil, fmt.Errorf("insert charge revision: %w", err)
		}
	} else {
		if _, err := tx.Exec(ctx, "UPDATE cob_revision SET response = $3, revised_at = $4 WHERE txid = $1 AND revision = $2", txID, revision.Number, revision.Response, revision.RevisedAt); err != nil {
			return nil, fmt.Errorf("update charge revision: %w", err)
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit charge revision: %w", err)
	}
	return append([]byte(nil), revision.Response...), nil
}

func (r *cobRepository) List(ctx context.Context, filter cob.ListFilter) (cob.ListPage, error) {
	conditions := []string{"created_at >= $1", "created_at <= $2"}
	args := []any{filter.Start, filter.End}
	addCondition := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}
	if filter.CPF != nil {
		addCondition("response #>> '{devedor,cpf}' = $%d", *filter.CPF)
	}
	if filter.CNPJ != nil {
		addCondition("response #>> '{devedor,cnpj}' = $%d", *filter.CNPJ)
	}
	if filter.LocationPresent != nil {
		addCondition("(response ? 'loc') = $%d", *filter.LocationPresent)
	}
	if filter.Status != nil {
		addCondition("response ->> 'status' = $%d", *filter.Status)
	}
	args = append(args, filter.PageSize)
	limitPlaceholder := len(args)
	args = append(args, int64(filter.Page)*int64(filter.PageSize))
	offsetPlaceholder := len(args)
	query := fmt.Sprintf(`
		WITH filtered AS (
			SELECT txid, response, created_at
			FROM cob
			WHERE %s
		), paged AS (
			SELECT txid, response, created_at
			FROM filtered
			ORDER BY created_at, txid
			LIMIT $%d OFFSET $%d
		)
		SELECT COALESCE(jsonb_agg(response ORDER BY created_at, txid), '[]'::jsonb),
		       (SELECT count(*) FROM filtered)
		FROM paged`, strings.Join(conditions, " AND "), limitPlaceholder, offsetPlaceholder)

	var encoded []byte
	var total int
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&encoded, &total); err != nil {
		return cob.ListPage{}, fmt.Errorf("query charges: %w", err)
	}
	items := make([]json.RawMessage, 0)
	if err := json.Unmarshal(encoded, &items); err != nil {
		return cob.ListPage{}, fmt.Errorf("decode charges: %w", err)
	}
	return cob.ListPage{Items: items, Total: total}, nil
}
