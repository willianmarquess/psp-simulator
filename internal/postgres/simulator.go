package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/willianmarquess/psp-simulator/internal/identity"
	"github.com/willianmarquess/psp-simulator/internal/money"
	"github.com/willianmarquess/psp-simulator/internal/pix"
	"github.com/willianmarquess/psp-simulator/internal/simulator"
)

type simulatorRepository struct{ pool *pgxpool.Pool }

// NewSimulatorRepository constructs persistent scenario/job management.
func NewSimulatorRepository(pool *pgxpool.Pool) *simulatorRepository {
	return &simulatorRepository{pool: pool}
}

func (r *simulatorRepository) SaveScenario(ctx context.Context, scenario simulator.Scenario) (simulator.Scenario, error) {
	receiver, err := identity.Receiver(ctx)
	if err != nil {
		return scenario, err
	}
	if err := scenario.Normalize(); err != nil {
		return scenario, err
	}
	amount, err := money.Parse(scenario.Amount)
	if err != nil {
		return scenario, err
	}
	scenario.ID = 0
	data, err := json.Marshal(scenario)
	if err != nil {
		return scenario, err
	}
	err = r.pool.QueryRow(ctx, `INSERT INTO scenario(receiver_id,amount_cents,config) VALUES($1,$2,$3) ON CONFLICT(receiver_id,amount_cents) DO UPDATE SET config=EXCLUDED.config RETURNING id`, receiver, amount, data).Scan(&scenario.ID)
	return scenario, err
}

func (r *simulatorRepository) Scenarios(ctx context.Context) ([]simulator.Scenario, error) {
	receiver, err := identity.Receiver(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(ctx, "SELECT id,config FROM scenario WHERE receiver_id=$1 ORDER BY id LIMIT 1000", receiver)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]simulator.Scenario, 0)
	for rows.Next() {
		var id int64
		var data []byte
		if err := rows.Scan(&id, &data); err != nil {
			return nil, err
		}
		var value simulator.Scenario
		if err := json.Unmarshal(data, &value); err != nil {
			return nil, err
		}
		value.ID = id
		items = append(items, value)
	}
	return items, rows.Err()
}

func (r *simulatorRepository) DeleteScenario(ctx context.Context, id int64) error {
	receiver, err := identity.Receiver(ctx)
	if err != nil {
		return err
	}
	tag, err := r.pool.Exec(ctx, "DELETE FROM scenario WHERE receiver_id=$1 AND id=$2", receiver, id)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return simulator.ErrNotFound
	}
	return nil
}

func (r *simulatorRepository) Jobs(ctx context.Context) ([]simulator.Job, error) {
	receiver, err := identity.Receiver(ctx)
	if err != nil {
		return nil, err
	}
	rows, err := r.pool.Query(ctx, "SELECT id,dedupe_key,kind,due_at,attempts,status,last_error FROM simulator_job WHERE receiver_id=$1 ORDER BY id DESC LIMIT 100", receiver)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := make([]simulator.Job, 0)
	for rows.Next() {
		var job simulator.Job
		if err := rows.Scan(&job.ID, &job.Reference, &job.Kind, &job.Due, &job.Attempts, &job.Status, &job.Error); err != nil {
			return nil, err
		}
		items = append(items, job)
	}
	return items, rows.Err()
}

// Claim leases one job. SKIP LOCKED permits independent simulator replicas.
func (r *simulatorRepository) Claim(ctx context.Context, kinds []string) (*simulator.Job, error) {
	var job simulator.Job
	err := r.pool.QueryRow(ctx, `UPDATE simulator_job SET locked_until=now()+interval '30 seconds',attempts=attempts+1 WHERE id=(SELECT id FROM simulator_job WHERE status='PENDING' AND kind=ANY($1::text[]) AND due_at<=now() AND (locked_until IS NULL OR locked_until<now()) ORDER BY due_at,id FOR UPDATE SKIP LOCKED LIMIT 1) RETURNING id,receiver_id,kind,payload,due_at,attempts,status`, kinds).Scan(&job.ID, &job.Receiver, &job.Kind, &job.Data, &job.Due, &job.Attempts, &job.Status)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	return &job, err
}

// Finish acknowledges an attempt, or schedules a bounded exponential retry.
func (r *simulatorRepository) Finish(ctx context.Context, job simulator.Job, failure error) error {
	status := "DONE"
	message := ""
	delay := time.Duration(0)
	if failure != nil {
		status = "PENDING"
		message = failure.Error()
		if len(message) > 300 {
			message = message[:300]
		}
		if job.Attempts >= 8 || errors.Is(failure, pix.ErrInvalid) || errors.Is(failure, pix.ErrNotFound) || errors.Is(failure, pix.ErrRefundNotFound) || errors.Is(failure, simulator.ErrInvalid) {
			status = "FAILED"
		}
		delay = time.Duration(1<<min(job.Attempts, 6)) * time.Second
	}
	_, err := r.pool.Exec(ctx, "UPDATE simulator_job SET status=$3,last_error=$4,locked_until=NULL,due_at=now()+$5::interval WHERE id=$1 AND attempts=$2 AND status='PENDING'", job.ID, job.Attempts, status, message, delay.String())
	return err
}

func enqueue(ctx context.Context, tx pgx.Tx, receiver, kind, key string, value any, due time.Time) error {
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO simulator_job(receiver_id,kind,dedupe_key,payload,due_at) VALUES($1,$2,$3,$4,$5) ON CONFLICT(receiver_id,kind,dedupe_key) DO NOTHING`, receiver, kind, key, data, due)
	return err
}
