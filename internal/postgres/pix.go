package postgres

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/willianmarquess/psp-simulator/internal/identity"
	"github.com/willianmarquess/psp-simulator/internal/pix"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

type pixRepository struct{ pool *pgxpool.Pool }

var _ pix.Repository = (*pixRepository)(nil)

// NewPixRepository constructs a transaction-backed received Pix repository.
func NewPixRepository(pool *pgxpool.Pool) *pixRepository { return &pixRepository{pool: pool} }

// rollback bounds cleanup even when the request deadline has expired.
func rollback(tx pgx.Tx) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	// ErrTxClosed after commit is expected; rollback cannot recover a failed
	// connection. pgx disposes of that connection rather than returning it idle.
	_ = tx.Rollback(ctx)
}

func (r *pixRepository) Receive(ctx context.Context, request pix.Receipt, hash [32]byte, now time.Time) (pixspec.Pix, error) {
	receiver, err := identity.Receiver(ctx)
	if err != nil {
		return pixspec.Pix{}, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return pixspec.Pix{}, err
	}
	defer rollback(tx)
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", "pix:"+request.EndToEndID); err != nil {
		return pixspec.Pix{}, err
	}
	var storedHash []byte
	var owner string
	err = tx.QueryRow(ctx, "SELECT receiver_id,request_hash FROM pix WHERE e2eid=$1", request.EndToEndID).Scan(&owner, &storedHash)
	if err == nil {
		if owner != receiver || !bytes.Equal(hash[:], storedHash) {
			return pixspec.Pix{}, pix.ErrInvalid
		}
		result, err := readPix(ctx, tx, receiver, request.EndToEndID)
		if err != nil {
			return pixspec.Pix{}, err
		}
		return result, tx.Commit(ctx)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return pixspec.Pix{}, err
	}
	var charge []byte
	if request.TxID != "" {
		if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtextextended($1,0))", receiver+":"+request.TxID); err != nil {
			return pixspec.Pix{}, err
		}
		if err := tx.QueryRow(ctx, "SELECT response FROM cob WHERE receiver_id=$1 AND txid=$2", receiver, request.TxID).Scan(&charge); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return pixspec.Pix{}, pix.ErrNotFound
			}
			return pixspec.Pix{}, err
		}
	}
	settled, err := pix.Settle(charge, request, now)
	if err != nil {
		return pixspec.Pix{}, err
	}
	encoded, err := json.Marshal(settled.Payment)
	if err != nil {
		return pixspec.Pix{}, err
	}
	var scenario []byte
	if request.TxID != "" {
		if err := tx.QueryRow(ctx, "SELECT scenario FROM cob WHERE receiver_id=$1 AND txid=$2", receiver, request.TxID).Scan(&scenario); err != nil {
			return pixspec.Pix{}, err
		}
	}
	_, err = tx.Exec(ctx, `INSERT INTO pix(e2eid,receiver_id,txid,request_hash,response,received_at,payer_cpf,payer_cnpj,purchase_cents,cash_cents,scenario) VALUES($1,$2,NULLIF($3,''),$4,$5,$6,NULLIF($7,''),NULLIF($8,''),$9,$10,$11)`, request.EndToEndID, receiver, request.TxID, hash[:], encoded, settled.Payment.Horario, request.PayerCPF, request.PayerCNPJ, settled.Purchase, settled.Cash, scenario)
	if err != nil {
		return pixspec.Pix{}, err
	}
	if settled.Charge != nil {
		if err := saveCharge(ctx, tx, receiver, request.TxID, settled.Charge, now); err != nil {
			return pixspec.Pix{}, err
		}
		if _, err := tx.Exec(ctx, "UPDATE simulator_job SET status='DONE' WHERE receiver_id=$1 AND kind='PAY' AND dedupe_key=$2 AND status='PENDING'", receiver, request.TxID); err != nil {
			return pixspec.Pix{}, err
		}
	}
	if err := onReceived(ctx, tx, receiver, request.EndToEndID, scenario, now); err != nil {
		return pixspec.Pix{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return pixspec.Pix{}, err
	}
	return settled.Payment, nil
}

func saveCharge(ctx context.Context, tx pgx.Tx, receiver, txid string, data []byte, now time.Time) error {
	var document map[string]json.RawMessage
	if err := json.Unmarshal(data, &document); err != nil {
		return err
	}
	var revision int32
	if err := json.Unmarshal(document["revisao"], &revision); err != nil {
		return err
	}
	if revision == 2147483647 {
		return pix.ErrInvalid
	}
	revision++
	encoded, err := json.Marshal(revision)
	if err != nil {
		return err
	}
	document["revisao"] = encoded
	data, err = json.Marshal(document)
	if err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "UPDATE cob SET response=$3 WHERE receiver_id=$1 AND txid=$2", receiver, txid, data); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, "INSERT INTO cob_revision(receiver_id,txid,revision,response,revised_at) VALUES($1,$2,$3,$4,$5)", receiver, txid, revision, data, now)
	return err
}

const pixDocument = `p.response || jsonb_build_object('devolucoes',COALESCE((SELECT jsonb_agg(r.response ORDER BY r.id) FROM refund r WHERE r.receiver_id=p.receiver_id AND r.e2eid=p.e2eid),'[]'::jsonb))`

type queryRower interface {
	QueryRow(context.Context, string, ...any) pgx.Row
}

func readPix(ctx context.Context, db queryRower, receiver, id string) (pixspec.Pix, error) {
	var data []byte
	err := db.QueryRow(ctx, "SELECT "+pixDocument+" FROM pix p WHERE p.receiver_id=$1 AND p.e2eid=$2", receiver, id).Scan(&data)
	if errors.Is(err, pgx.ErrNoRows) {
		return pixspec.Pix{}, pix.ErrNotFound
	}
	if err != nil {
		return pixspec.Pix{}, err
	}
	var response pixspec.Pix
	if err := json.Unmarshal(data, &response); err != nil {
		return pixspec.Pix{}, err
	}
	return response, nil
}

func (r *pixRepository) Get(ctx context.Context, id string) (pixspec.Pix, error) {
	receiver, err := identity.Receiver(ctx)
	if err != nil {
		return pixspec.Pix{}, err
	}
	return readPix(ctx, r.pool, receiver, id)
}

func (r *pixRepository) List(ctx context.Context, filter pix.Filter) (pixspec.PixConsultados, error) {
	receiver, err := identity.Receiver(ctx)
	if err != nil {
		return pixspec.PixConsultados{}, err
	}
	p := filter.Parameters
	conditions := []string{"p.receiver_id=$1", "p.received_at >= $2", "p.received_at <= $3"}
	args := []any{receiver, p.Inicio, p.Fim}
	add := func(condition string, value any) {
		args = append(args, value)
		conditions = append(conditions, fmt.Sprintf(condition, len(args)))
	}
	if p.Cpf != nil {
		add("p.payer_cpf=$%d", *p.Cpf)
	}
	if p.Cnpj != nil {
		add("p.payer_cnpj=$%d", *p.Cnpj)
	}
	if p.Txid != nil {
		add("p.txid=$%d", *p.Txid)
	}
	if p.TxIdPresente != nil {
		add("(p.txid IS NOT NULL)=$%d", *p.TxIdPresente)
	}
	if p.DevolucaoPresente != nil {
		add("EXISTS(SELECT 1 FROM refund r WHERE r.receiver_id=p.receiver_id AND r.e2eid=p.e2eid)=$%d", *p.DevolucaoPresente)
	}
	if p.FinalidadeMED != nil {
		add("EXISTS(SELECT 1 FROM refund r WHERE r.receiver_id=p.receiver_id AND r.e2eid=p.e2eid AND r.response->>'natureza' IN ('MED_OPERACIONAL','MED_FRAUDE','MED_PIX_AUTOMATICO'))=$%d", *p.FinalidadeMED)
	}
	args = append(args, p.Paginacao.ItensPorPagina, int64(p.Paginacao.PaginaAtual)*int64(p.Paginacao.ItensPorPagina))
	query := fmt.Sprintf(`WITH filtered AS (SELECT p.e2eid,p.received_at,%s AS document FROM pix p WHERE %s), paged AS (SELECT * FROM filtered ORDER BY received_at,e2eid LIMIT $%d OFFSET $%d) SELECT COALESCE(jsonb_agg(document ORDER BY received_at,e2eid),'[]'::jsonb),(SELECT count(*) FROM filtered) FROM paged`, pixDocument, strings.Join(conditions, " AND "), len(args)-1, len(args))
	var data []byte
	var total int
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&data, &total); err != nil {
		return pixspec.PixConsultados{}, err
	}
	items := make([]pixspec.Pix, 0)
	if err := json.Unmarshal(data, &items); err != nil {
		return pixspec.PixConsultados{}, err
	}
	p.Paginacao.QuantidadeTotalDeItens = total
	p.Paginacao.QuantidadeDePaginas = 1
	if total > 0 {
		p.Paginacao.QuantidadeDePaginas = (total + p.Paginacao.ItensPorPagina - 1) / p.Paginacao.ItensPorPagina
	}
	return pixspec.PixConsultados{Parametros: p, Pix: &items}, nil
}
