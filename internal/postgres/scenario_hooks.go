package postgres

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/willianmarquess/psp-simulator/internal/cob"
	"github.com/willianmarquess/psp-simulator/internal/money"
	"github.com/willianmarquess/psp-simulator/internal/pix"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
	"github.com/willianmarquess/psp-simulator/internal/simulator"
)

func scheduleCharge(ctx context.Context, tx pgx.Tx, receiver, txid string, data []byte, created time.Time) error {
	var charge struct {
		Key      string `json:"chave"`
		Calendar struct {
			Expiration int32 `json:"expiracao"`
		} `json:"calendario"`
		Amount struct {
			Original   string `json:"original"`
			Withdrawal *struct {
				Cash *struct {
					Amount string `json:"valor"`
				} `json:"saque"`
				Change *struct {
					Amount string `json:"valor"`
				} `json:"troco"`
			} `json:"retirada"`
		} `json:"valor"`
	}
	if err := json.Unmarshal(data, &charge); err != nil {
		return err
	}
	total, err := money.Parse(charge.Amount.Original)
	if err != nil {
		return err
	}
	var withdrawal *string
	if charge.Amount.Withdrawal != nil {
		if charge.Amount.Withdrawal.Cash != nil {
			withdrawal = &charge.Amount.Withdrawal.Cash.Amount
		}
		if charge.Amount.Withdrawal.Change != nil {
			withdrawal = &charge.Amount.Withdrawal.Change.Amount
		}
		if withdrawal != nil {
			cash, err := money.Parse(*withdrawal)
			if err != nil {
				return err
			}
			total += cash
		}
	}
	var config []byte
	err = tx.QueryRow(ctx, "SELECT config FROM scenario WHERE receiver_id=$1 AND amount_cents=$2", receiver, total).Scan(&config)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var scenario simulator.Scenario
	if err := json.Unmarshal(config, &scenario); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "UPDATE cob SET scenario=$3 WHERE receiver_id=$1 AND txid=$2", receiver, txid, config); err != nil {
		return err
	}
	if scenario.PayAfter == nil && scenario.PayBeforeExpiry == nil {
		return nil
	}
	due := created
	expires := created.Add(time.Duration(charge.Calendar.Expiration) * time.Second)
	if scenario.PayAfter != nil {
		due = due.Add(time.Duration(*scenario.PayAfter) * time.Second)
	}
	if scenario.PayBeforeExpiry != nil {
		due = expires.Add(-time.Duration(*scenario.PayBeforeExpiry) * time.Second)
	}
	if due.Before(created) || !due.Before(expires) || total <= 0 {
		return cob.ErrInvalid
	}
	var entropy [16]byte
	if _, err := rand.Read(entropy[:]); err != nil {
		return err
	}
	command := simulator.Command{Receipt: &pix.Receipt{EndToEndID: hex.EncodeToString(entropy[:]), TxID: txid, Key: charge.Key, Amount: money.Format(total), Withdrawal: withdrawal}}
	return enqueue(ctx, tx, receiver, "PAY", txid, command, due)
}

func onReceived(ctx context.Context, tx pgx.Tx, receiver, e2e string, config []byte, now time.Time) error {
	if err := enqueueWebhook(ctx, tx, receiver, e2e, "received:"+e2e, now); err != nil {
		return err
	}
	if len(config) == 0 {
		return nil
	}
	var scenario simulator.Scenario
	if err := json.Unmarshal(config, &scenario); err != nil {
		return err
	}
	if s := scenario.Spontaneous; s != nil {
		nature := pixspec.DevolucaoSolicitadaNatureza(s.Nature)
		command := simulator.Command{EndToEndID: e2e, RefundID: "spontaneous", Status: scenario.RefundResult, Refund: &pixspec.DevolucaoSolicitada{Valor: s.Amount, Natureza: &nature}}
		return enqueue(ctx, tx, receiver, "SPONTANEOUS", e2e, command, now.Add(time.Duration(s.After)*time.Second))
	}
	return nil
}

func applyRefundScenario(ctx context.Context, tx pgx.Tx, receiver, e2e, id string, result *pixspec.Devolucao, now time.Time) error {
	var config []byte
	if err := tx.QueryRow(ctx, "SELECT scenario FROM pix WHERE receiver_id=$1 AND e2eid=$2", receiver, e2e).Scan(&config); err != nil {
		return err
	}
	if len(config) == 0 {
		return nil
	}
	var scenario simulator.Scenario
	if err := json.Unmarshal(config, &scenario); err != nil {
		return err
	}
	switch scenario.RefundMode {
	case "SINCRONO":
		result.Status = pixspec.DevolucaoStatus(scenario.RefundResult)
		if result.Status == "DEVOLVIDO" {
			result.Horario.Liquidacao = &now
		} else {
			reason := "Falha síncrona configurada"
			result.Motivo = &reason
		}
	case "ASSINCRONO":
		return enqueue(ctx, tx, receiver, "REFUND", e2e+":"+id, simulator.Command{EndToEndID: e2e, RefundID: id, Status: scenario.RefundResult}, now.Add(time.Duration(scenario.RefundAfter)*time.Second))
	}
	return nil
}

func enqueueWebhook(ctx context.Context, tx pgx.Tx, receiver, e2e, event string, now time.Time) error {
	var destination string
	err := tx.QueryRow(ctx, `SELECT w.url FROM pix p JOIN webhook w ON w.receiver_id=p.receiver_id AND w.key=p.response->>'chave' WHERE p.receiver_id=$1 AND p.e2eid=$2 AND p.txid IS NOT NULL`, receiver, e2e).Scan(&destination)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	payment, err := readPix(ctx, tx, receiver, e2e)
	if err != nil {
		return err
	}
	body, err := json.Marshal(map[string]any{"pix": []pixspec.Pix{payment}})
	if err != nil {
		return err
	}
	return enqueue(ctx, tx, receiver, "WEBHOOK", event, simulator.Command{URL: destination, Body: body}, now)
}
