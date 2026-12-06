package postgres

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/willianmarquess/psp-simulator/internal/cob"
	"github.com/willianmarquess/psp-simulator/internal/qrcode"
)

func (r *cobRepository) bindLocation(ctx context.Context, tx pgx.Tx, receiver, txid string, data []byte, now time.Time) ([]byte, error) {
	var document map[string]json.RawMessage
	if err := json.Unmarshal(data, &document); err != nil {
		return nil, fmt.Errorf("decode location document: %w", err)
	}
	var loc struct {
		ID   int64  `json:"id"`
		Type string `json:"tipoCob"`
	}
	if raw := document["loc"]; raw != nil {
		if err := json.Unmarshal(raw, &loc); err != nil {
			return nil, cob.ErrInvalid
		}
		if loc.ID <= 0 || (loc.Type != "" && loc.Type != "cob") {
			return nil, cob.ErrInvalid
		}
	}
	var token string
	var created time.Time
	if loc.ID != 0 {
		var assigned *string
		err := tx.QueryRow(ctx, "SELECT token, created_at, txid FROM location WHERE receiver_id=$1 AND id=$2 FOR UPDATE", receiver, loc.ID).Scan(&token, &created, &assigned)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && assigned != nil && *assigned != txid) {
			return nil, cob.ErrInvalid
		}
		if err != nil {
			return nil, fmt.Errorf("lookup location: %w", err)
		}
		if _, err := tx.Exec(ctx, "UPDATE location SET txid=NULL WHERE receiver_id=$1 AND txid=$2 AND id<>$3", receiver, txid, loc.ID); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, "UPDATE location SET txid=$3 WHERE receiver_id=$1 AND id=$2", receiver, loc.ID, txid); err != nil {
			return nil, err
		}
	} else {
		var entropy [16]byte
		if _, err := rand.Read(entropy[:]); err != nil {
			return nil, fmt.Errorf("generate location token: %w", err)
		}
		token = hex.EncodeToString(entropy[:])
		created = now
		if err := tx.QueryRow(ctx, "INSERT INTO location(receiver_id, token, txid, created_at) VALUES($1,$2,$3,$4) RETURNING id", receiver, token, txid, created).Scan(&loc.ID); err != nil {
			return nil, fmt.Errorf("insert location: %w", err)
		}
	}
	location := r.locationBase + "/qr/" + token
	code, err := qrcode.Dynamic(location)
	if err != nil {
		return nil, err
	}
	values := map[string]any{
		"loc":      map[string]any{"id": loc.ID, "location": location, "tipoCob": "cob", "criacao": created},
		"location": location, "pixCopiaECola": code,
	}
	for key, value := range values {
		encoded, err := json.Marshal(value)
		if err != nil {
			return nil, err
		}
		document[key] = encoded
	}
	return json.Marshal(document)
}

// Payload retrieves the current active charge using its opaque public token.
func (r *cobRepository) Payload(ctx context.Context, token string) ([]byte, error) {
	var data []byte
	err := r.pool.QueryRow(ctx, `SELECT c.response FROM location l JOIN cob c ON c.receiver_id=l.receiver_id AND c.txid=l.txid WHERE l.token=$1`, token).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, cob.ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("lookup payload: %w", err)
	}
	return data, nil
}
