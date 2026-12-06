package simulator

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"strconv"
	"time"

	"github.com/willianmarquess/psp-simulator/internal/identity"
	"github.com/willianmarquess/psp-simulator/internal/pix"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

// JobStore supplies leased jobs and attempt acknowledgement.
type JobStore interface {
	Claim(context.Context, []string) (*Job, error)
	Finish(context.Context, Job, error) error
}

// Payments is the business API used by delayed simulator commands.
type Payments interface {
	Receive(context.Context, pix.Receipt) (pixspec.Pix, error)
	Refund(context.Context, string, string, pixspec.DevolucaoSolicitada) (pixspec.Devolucao, error)
	CompleteRefund(context.Context, string, string, string) (pixspec.Devolucao, error)
}

// Command is a durable payload. Callback bodies are snapshots at event creation.
type Command struct {
	Receipt    *pix.Receipt                 `json:"pagamento,omitempty"`
	EndToEndID string                       `json:"e2eid,omitempty"`
	RefundID   string                       `json:"devolucaoId,omitempty"`
	Refund     *pixspec.DevolucaoSolicitada `json:"devolucao,omitempty"`
	Status     string                       `json:"status,omitempty"`
	URL        string                       `json:"url,omitempty"`
	Body       json.RawMessage              `json:"body,omitempty"`
}

// Worker polls durable jobs. Run exits when ctx is canceled; its caller waits
// before closing the pool. A lease exceeds the per-attempt processing deadline.
type Worker struct {
	Kinds    []string
	Store    JobStore
	Payments Payments
	Clients  []identity.Client
	Policy   WebhookPolicy
	Logger   *slog.Logger
}

// Run processes jobs synchronously; additional app replicas can claim other jobs.
func (w *Worker) Run(ctx context.Context) {
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for ctx.Err() == nil {
		job, err := w.Store.Claim(ctx, w.Kinds)
		if err != nil {
			w.Logger.ErrorContext(ctx, "claim simulator job failed")
		}
		if err == nil && job != nil {
			attemptCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
			failure := w.execute(attemptCtx, *job)
			cancel()
			if err := w.Store.Finish(ctx, *job, failure); err != nil {
				w.Logger.ErrorContext(ctx, "acknowledge simulator job failed", "job_id", job.ID)
			}
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *Worker) execute(ctx context.Context, job Job) error {
	var command Command
	if err := json.Unmarshal(job.Data, &command); err != nil {
		return errors.New("invalid persisted command")
	}
	if job.Kind == "WEBHOOK" {
		return w.Policy.Send(ctx, command.URL, command.Body, strconv.FormatInt(job.ID, 10))
	}
	var client identity.Client
	for _, candidate := range w.Clients {
		if candidate.Receiver == job.Receiver {
			client.Receiver = candidate.Receiver
			client.Keys = append(client.Keys, candidate.Keys...)
		}
	}
	if client.Receiver == "" {
		return errors.New("scenario receiver is no longer configured")
	}
	ctx = identity.WithClient(ctx, client)
	switch job.Kind {
	case "PAY":
		if command.Receipt == nil {
			return ErrInvalid
		}
		_, err := w.Payments.Receive(ctx, *command.Receipt)
		return err
	case "REFUND":
		_, err := w.Payments.CompleteRefund(ctx, command.EndToEndID, command.RefundID, command.Status)
		return err
	case "SPONTANEOUS":
		if command.Refund == nil {
			return ErrInvalid
		}
		refund, err := w.Payments.Refund(ctx, command.EndToEndID, command.RefundID, *command.Refund)
		if err != nil {
			return err
		}
		if refund.Status != "EM_PROCESSAMENTO" {
			return nil
		}
		if command.Status == "" {
			command.Status = "DEVOLVIDO"
		}
		_, err = w.Payments.CompleteRefund(ctx, command.EndToEndID, command.RefundID, command.Status)
		return err
	default:
		return ErrInvalid
	}
}
