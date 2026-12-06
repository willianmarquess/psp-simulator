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
	"github.com/willianmarquess/psp-simulator/internal/identity"
	"github.com/willianmarquess/psp-simulator/internal/money"
	"github.com/willianmarquess/psp-simulator/internal/pix"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

func (r *pixRepository) Refund(ctx context.Context, e2e, id string, request pixspec.DevolucaoSolicitada, now time.Time) (pixspec.Devolucao, error) {
	receiver, err := identity.Receiver(ctx)
	if err != nil {
		return pixspec.Devolucao{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return pixspec.Devolucao{}, err
	}
	defer rollback(tx)
	var received time.Time
	var purchase, cash int64
	// Every reservation/completion locks the same Pix row before examining
	// balances. This serializes partial refunds across all ids and replicas.
	err = tx.QueryRow(ctx, "SELECT received_at,purchase_cents,cash_cents FROM pix WHERE receiver_id=$1 AND e2eid=$2 FOR UPDATE", receiver, e2e).Scan(&received, &purchase, &cash)
	if errors.Is(err, pgx.ErrNoRows) {
		return pixspec.Devolucao{}, pix.ErrNotFound
	}
	if err != nil {
		return pixspec.Devolucao{}, err
	}
	encoded, err := json.Marshal(request)
	if err != nil {
		return pixspec.Devolucao{}, err
	}
	var same bool
	var data []byte
	err = tx.QueryRow(ctx, "SELECT request=$4::jsonb,response FROM refund WHERE receiver_id=$1 AND e2eid=$2 AND id=$3", receiver, e2e, id, encoded).Scan(&same, &data)
	if err == nil {
		if !same {
			return pixspec.Devolucao{}, pix.ErrInvalid
		}
		var result pixspec.Devolucao
		if err := json.Unmarshal(data, &result); err != nil {
			return pixspec.Devolucao{}, err
		}
		return result, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return pixspec.Devolucao{}, err
	}
	if received.After(now) || now.After(received.Add(90*24*time.Hour)) {
		return pixspec.Devolucao{}, pix.ErrInvalid
	}
	amount, err := money.Parse(request.Valor)
	if err != nil || amount <= 0 || request.Natureza == nil {
		return pixspec.Devolucao{}, pix.ErrInvalid
	}
	nature := string(*request.Natureza)
	limit := purchase
	if nature == "RETIRADA" {
		limit = cash
	}
	var reserved int64
	if err := tx.QueryRow(ctx, "SELECT COALESCE(sum(amount_cents),0)::bigint FROM refund WHERE receiver_id=$1 AND e2eid=$2 AND nature=$3 AND status<>'NAO_REALIZADO'", receiver, e2e, nature).Scan(&reserved); err != nil {
		return pixspec.Devolucao{}, err
	}
	if amount > limit-reserved {
		return pixspec.Devolucao{}, pix.ErrInvalid
	}
	var entropy [8]byte
	if _, err := rand.Read(entropy[:]); err != nil {
		return pixspec.Devolucao{}, err
	}
	result := pixspec.Devolucao{Id: id, Valor: request.Valor, Natureza: (*pixspec.DevolucaoNatureza)(request.Natureza), Descricao: request.Descricao, Status: pixspec.DevolucaoStatus("EM_PROCESSAMENTO"), RtrId: "D00000000" + now.Format("20060102") + hex.EncodeToString(entropy[:])[:15]}
	result.Horario.Solicitacao = &now
	if err := applyRefundScenario(ctx, tx, receiver, e2e, id, &result, now); err != nil {
		return pixspec.Devolucao{}, err
	}
	data, err = json.Marshal(result)
	if err != nil {
		return pixspec.Devolucao{}, err
	}
	_, err = tx.Exec(ctx, "INSERT INTO refund(receiver_id,e2eid,id,request,response,nature,amount_cents,status) VALUES($1,$2,$3,$4,$5,$6,$7,$8)", receiver, e2e, id, encoded, data, nature, amount, result.Status)
	if err != nil {
		return pixspec.Devolucao{}, err
	}
	if err := updateChargePix(ctx, tx, receiver, e2e, now); err != nil {
		return pixspec.Devolucao{}, err
	}
	if result.Status != "EM_PROCESSAMENTO" {
		if err := enqueueWebhook(ctx, tx, receiver, e2e, "refund:"+e2e+":"+id+":"+string(result.Status), now); err != nil {
			return pixspec.Devolucao{}, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return pixspec.Devolucao{}, err
	}
	return result, nil
}

func (r *pixRepository) GetRefund(ctx context.Context, e2e, id string) (pixspec.Devolucao, error) {
	receiver, err := identity.Receiver(ctx)
	if err != nil {
		return pixspec.Devolucao{}, err
	}
	return readRefund(ctx, r.pool, receiver, e2e, id)
}

func readRefund(ctx context.Context, db queryRower, receiver, e2e, id string) (pixspec.Devolucao, error) {
	var data []byte
	err := db.QueryRow(ctx, "SELECT response FROM refund WHERE receiver_id=$1 AND e2eid=$2 AND id=$3", receiver, e2e, id).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		return pixspec.Devolucao{}, pix.ErrRefundNotFound
	}
	if err != nil {
		return pixspec.Devolucao{}, err
	}
	var result pixspec.Devolucao
	if err := json.Unmarshal(data, &result); err != nil {
		return pixspec.Devolucao{}, err
	}
	return result, nil
}

func (r *pixRepository) CompleteRefund(ctx context.Context, e2e, id, status string, now time.Time) (pixspec.Devolucao, error) {
	receiver, err := identity.Receiver(ctx)
	if err != nil {
		return pixspec.Devolucao{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return pixspec.Devolucao{}, err
	}
	defer rollback(tx)
	var exists string
	if err := tx.QueryRow(ctx, "SELECT e2eid FROM pix WHERE receiver_id=$1 AND e2eid=$2 FOR UPDATE", receiver, e2e).Scan(&exists); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pixspec.Devolucao{}, pix.ErrNotFound
		}
		return pixspec.Devolucao{}, err
	}
	result, err := readRefund(ctx, tx, receiver, e2e, id)
	if err != nil {
		return pixspec.Devolucao{}, err
	}
	if string(result.Status) == status {
		return result, tx.Commit(ctx)
	}
	if result.Status != "EM_PROCESSAMENTO" {
		return pixspec.Devolucao{}, pix.ErrInvalid
	}
	result.Status = pixspec.DevolucaoStatus(status)
	if status == "DEVOLVIDO" {
		result.Horario.Liquidacao = &now
	} else {
		reason := "Falha simulada no processamento"
		result.Motivo = &reason
	}
	data, err := json.Marshal(result)
	if err != nil {
		return pixspec.Devolucao{}, err
	}
	if _, err := tx.Exec(ctx, "UPDATE refund SET status=$4,response=$5 WHERE receiver_id=$1 AND e2eid=$2 AND id=$3", receiver, e2e, id, status, data); err != nil {
		return pixspec.Devolucao{}, err
	}
	if err := updateChargePix(ctx, tx, receiver, e2e, now); err != nil {
		return pixspec.Devolucao{}, err
	}
	if err := enqueueWebhook(ctx, tx, receiver, e2e, "refund:"+e2e+":"+id+":"+status, now); err != nil {
		return pixspec.Devolucao{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return pixspec.Devolucao{}, err
	}
	return result, nil
}

func updateChargePix(ctx context.Context, tx pgx.Tx, receiver, e2e string, now time.Time) error {
	var txid *string
	if err := tx.QueryRow(ctx, "SELECT txid FROM pix WHERE receiver_id=$1 AND e2eid=$2", receiver, e2e).Scan(&txid); err != nil {
		return err
	}
	if txid == nil {
		return nil
	}
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", receiver+":"+*txid); err != nil {
		return err
	}
	var data []byte
	err := tx.QueryRow(ctx, `SELECT jsonb_set(c.response,'{pix}',(SELECT jsonb_agg(`+pixDocument+` ORDER BY p.received_at,p.e2eid) FROM pix p WHERE p.receiver_id=c.receiver_id AND p.txid=c.txid)) FROM cob c WHERE c.receiver_id=$1 AND c.txid=$2`, receiver, *txid).Scan(&data)
	if err != nil {
		return fmt.Errorf("update charge payments: %w", err)
	}
	return saveCharge(ctx, tx, receiver, *txid, data, now)
}
