package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/willianmarquess/psp-simulator/internal/identity"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
	"github.com/willianmarquess/psp-simulator/internal/simulator"
)

func (r *simulatorRepository) SetWebhook(ctx context.Context, key, destination string) error {
	client, ok := identity.FromContext(ctx)
	if !ok || !client.Owns(key) {
		return simulator.ErrInvalid
	}
	_, err := r.pool.Exec(ctx, `INSERT INTO webhook(receiver_id,key,url,created_at) VALUES($1,$2,$3,$4) ON CONFLICT(receiver_id,key) DO UPDATE SET url=EXCLUDED.url,created_at=EXCLUDED.created_at`, client.Receiver, key, destination, time.Now().UTC())
	return err
}

func (r *simulatorRepository) Webhook(ctx context.Context, key string) (pixspec.WebhookCompleto, error) {
	client, ok := identity.FromContext(ctx)
	if !ok || !client.Owns(key) {
		return pixspec.WebhookCompleto{}, simulator.ErrNotFound
	}
	result := pixspec.WebhookCompleto{Cnpj: "00000000000000"}
	var created time.Time
	err := r.pool.QueryRow(ctx, "SELECT url,created_at FROM webhook WHERE receiver_id=$1 AND key=$2", client.Receiver, key).Scan(&result.WebhookUrl, &created)
	if errors.Is(err, pgx.ErrNoRows) {
		return result, simulator.ErrNotFound
	}
	result.Criacao = &created
	return result, err
}

func (r *simulatorRepository) DeleteWebhook(ctx context.Context, key string) error {
	client, ok := identity.FromContext(ctx)
	if !ok || !client.Owns(key) {
		return simulator.ErrNotFound
	}
	tag, err := r.pool.Exec(ctx, "DELETE FROM webhook WHERE receiver_id=$1 AND key=$2", client.Receiver, key)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return simulator.ErrNotFound
	}
	return nil
}

func (r *simulatorRepository) Webhooks(ctx context.Context, filter pixspec.ParametrosConsultaWebhooks) (pixspec.WebhooksConsultados, error) {
	receiver, err := identity.Receiver(ctx)
	if err != nil {
		return pixspec.WebhooksConsultados{}, err
	}
	conditions := []string{"receiver_id=$1"}
	args := []any{receiver}
	if filter.Inicio != nil {
		args = append(args, *filter.Inicio)
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", len(args)))
	}
	if filter.Fim != nil {
		args = append(args, *filter.Fim)
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", len(args)))
	}
	p := filter.Paginacao
	args = append(args, p.ItensPorPagina, int64(p.PaginaAtual)*int64(p.ItensPorPagina))
	query := fmt.Sprintf(`WITH filtered AS (SELECT url,created_at FROM webhook WHERE %s), paged AS (SELECT * FROM filtered ORDER BY created_at,url LIMIT $%d OFFSET $%d) SELECT COALESCE(jsonb_agg(jsonb_build_object('cnpj','00000000000000','webhookUrl',url,'criacao',created_at) ORDER BY created_at,url),'[]'::jsonb),(SELECT count(*) FROM filtered) FROM paged`, strings.Join(conditions, " AND "), len(args)-1, len(args))
	var data []byte
	var total int
	if err := r.pool.QueryRow(ctx, query, args...).Scan(&data, &total); err != nil {
		return pixspec.WebhooksConsultados{}, err
	}
	items := make([]pixspec.WebhookCompleto, 0)
	if err := json.Unmarshal(data, &items); err != nil {
		return pixspec.WebhooksConsultados{}, err
	}
	p.QuantidadeTotalDeItens = total
	p.QuantidadeDePaginas = 1
	if total > 0 {
		p.QuantidadeDePaginas = (total + p.ItensPorPagina - 1) / p.ItensPorPagina
	}
	return pixspec.WebhooksConsultados{Parametros: &filter, Webhooks: items}, nil
}
