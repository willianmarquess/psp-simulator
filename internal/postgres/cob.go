package postgres

import (
	"bytes"
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/willianmarquess/psp-simulator/internal/cob"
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
	if err := tx.Commit(ctx); err != nil {
		return nil, fmt.Errorf("commit charge creation: %w", err)
	}
	return append([]byte(nil), record.Response...), nil
}

func (r *cobRepository) Get(ctx context.Context, txID string) ([]byte, error) {
	var response []byte
	if err := r.pool.QueryRow(ctx, "SELECT response FROM cob WHERE txid = $1", txID).Scan(&response); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, cob.ErrNotFound
		}
		return nil, fmt.Errorf("query charge: %w", err)
	}
	return response, nil
}
