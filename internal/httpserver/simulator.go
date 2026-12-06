package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/willianmarquess/psp-simulator/internal/cob"
	"github.com/willianmarquess/psp-simulator/internal/money"
	"github.com/willianmarquess/psp-simulator/internal/pix"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
	"github.com/willianmarquess/psp-simulator/internal/simulator"
)

// SimulationStore is the management API for scenarios and webhook registrations.
type SimulationStore interface {
	SaveScenario(context.Context, simulator.Scenario) (simulator.Scenario, error)
	Scenarios(context.Context) ([]simulator.Scenario, error)
	DeleteScenario(context.Context, int64) error
	Jobs(context.Context) ([]simulator.Job, error)
	SetWebhook(context.Context, string, string) error
	Webhook(context.Context, string) (pixspec.WebhookCompleto, error)
	DeleteWebhook(context.Context, string) error
	Webhooks(context.Context, pixspec.ParametrosConsultaWebhooks) (pixspec.WebhooksConsultados, error)
}

func registerSimulationRoutes(app *fiber.App, cfg Config) {
	store := cfg.SimulationStore
	// /simulator authentication is registered with the manual Pix commands.
	app.Post("/simulator/scenarios", func(c fiber.Ctx) error {
		var request simulator.Scenario
		if err := json.Unmarshal(c.Body(), &request); err != nil {
			return simulationError(simulator.ErrInvalid)
		}
		if err := request.Normalize(); err != nil {
			return simulationError(err)
		}
		response, err := store.SaveScenario(c.Context(), request)
		if err != nil {
			return simulationError(err)
		}
		return c.Status(201).JSON(response)
	})
	app.Get("/simulator/scenarios", func(c fiber.Ctx) error {
		response, err := store.Scenarios(c.Context())
		if err != nil {
			return simulationError(err)
		}
		return c.JSON(response)
	})
	app.Delete("/simulator/scenarios/:id", func(c fiber.Ctx) error {
		id, err := strconv.ParseInt(c.Params("id"), 10, 64)
		if err != nil || id <= 0 {
			return simulationError(simulator.ErrInvalid)
		}
		if err := store.DeleteScenario(c.Context(), id); err != nil {
			return simulationError(err)
		}
		return c.SendStatus(204)
	})
	app.Get("/simulator/jobs", func(c fiber.Ctx) error {
		response, err := store.Jobs(c.Context())
		if err != nil {
			return simulationError(err)
		}
		return c.JSON(response)
	})
	app.Post("/simulator/cob/:txid/pagar", func(c fiber.Ctx) error {
		var request pix.Receipt
		if len(c.Body()) > 0 {
			if err := json.Unmarshal(c.Body(), &request); err != nil {
				return simulationError(simulator.ErrInvalid)
			}
		}
		charge, err := cfg.CobReader.Get(c.Context(), c.Params("txid"), nil)
		if err != nil {
			if errors.Is(err, cob.ErrNotFound) {
				return newAPIError(404, "CobNaoEncontrado", "Cobrança Não Encontrada", "Cobrança inexistente")
			}
			if errors.Is(err, cob.ErrUnavailable) {
				return newAPIError(503, "ServicoIndisponivel", "Serviço Indisponível", "O serviço não está disponível no momento")
			}
			return err
		}
		if charge.Valor == nil || charge.Chave == nil {
			return simulationError(simulator.ErrInvalid)
		}
		request.TxID = c.Params("txid")
		request.Key = *charge.Chave
		if request.EndToEndID == "" {
			var entropy [16]byte
			if _, err := rand.Read(entropy[:]); err != nil {
				return err
			}
			request.EndToEndID = hex.EncodeToString(entropy[:])
		}
		if request.Amount == "" {
			original, err := money.Parse(charge.Valor.Original)
			if err != nil {
				return err
			}
			if charge.Valor.Retirada != nil {
				data, err := json.Marshal(charge.Valor.Retirada)
				if err != nil {
					return err
				}
				var groups map[string]struct {
					Amount string `json:"valor"`
				}
				if err := json.Unmarshal(data, &groups); err != nil {
					return err
				}
				for _, group := range groups {
					value := group.Amount
					if request.Withdrawal != nil {
						value = *request.Withdrawal
					}
					cash, err := money.Parse(value)
					if err != nil {
						return simulationError(simulator.ErrInvalid)
					}
					original += cash
					request.Withdrawal = &value
				}
			}
			request.Amount = money.Format(original)
		}
		response, err := cfg.PixService.Receive(c.Context(), request)
		if err != nil {
			return pixError(err, "RequisicaoInvalida")
		}
		return c.Status(201).JSON(response)
	})
}

func registerWebhookRoutes(app *fiber.App, cfg Config) {
	app.Use("/webhook", authenticate(cfg.Clients, "webhook"))
	app.Put("/webhook/:key", func(c fiber.Ctx) error {
		var request pixspec.WebhookSolicitado
		if err := json.Unmarshal(c.Body(), &request); err != nil {
			return webhookError(simulator.ErrInvalid)
		}
		if err := cfg.WebhookPolicy.ValidateURL(request.WebhookUrl); err != nil {
			return webhookError(err)
		}
		if err := cfg.SimulationStore.SetWebhook(c.Context(), c.Params("key"), request.WebhookUrl); err != nil {
			return webhookError(err)
		}
		return c.SendStatus(200)
	})
	app.Get("/webhook/:key", func(c fiber.Ctx) error {
		response, err := cfg.SimulationStore.Webhook(c.Context(), c.Params("key"))
		if err != nil {
			return webhookError(err)
		}
		return c.JSON(response)
	})
	app.Delete("/webhook/:key", func(c fiber.Ctx) error {
		if err := cfg.SimulationStore.DeleteWebhook(c.Context(), c.Params("key")); err != nil {
			return webhookError(err)
		}
		return c.SendStatus(204)
	})
	app.Get("/webhook", func(c fiber.Ctx) error {
		p := pixspec.ParametrosConsultaWebhooks{Paginacao: &pixspec.Paginacao{ItensPorPagina: 100}}
		for name, target := range map[string]**time.Time{"inicio": &p.Inicio, "fim": &p.Fim} {
			if c.Request().URI().QueryArgs().Has(name) {
				value, err := time.Parse(time.RFC3339, c.Query(name))
				if err != nil {
					return newAPIError(400, "WebhookConsultaInvalida", "Consulta Inválida", "Período inválido")
				}
				*target = &value
			}
		}
		for name, target := range map[string]*int{"paginacao.paginaAtual": &p.Paginacao.PaginaAtual, "paginacao.itensPorPagina": &p.Paginacao.ItensPorPagina} {
			if c.Request().URI().QueryArgs().Has(name) {
				value, err := strconv.ParseInt(c.Query(name), 10, 32)
				if err != nil {
					return newAPIError(400, "WebhookConsultaInvalida", "Consulta Inválida", "Paginação inválida")
				}
				*target = int(value)
			}
		}
		if (p.Inicio != nil && p.Fim != nil && p.Fim.Before(*p.Inicio)) || p.Paginacao.PaginaAtual < 0 || p.Paginacao.ItensPorPagina < 1 || p.Paginacao.ItensPorPagina > 1000 {
			return newAPIError(400, "WebhookConsultaInvalida", "Consulta Inválida", "Filtros inválidos")
		}
		response, err := cfg.SimulationStore.Webhooks(c.Context(), p)
		if err != nil {
			return webhookError(err)
		}
		return c.JSON(response)
	})
}

func simulationError(err error) error {
	if errors.Is(err, simulator.ErrInvalid) {
		return newAPIError(400, "RequisicaoInvalida", "Cenário Inválido", "Confira os campos e os valores do cenário")
	}
	if errors.Is(err, simulator.ErrNotFound) {
		return newAPIError(404, "NaoEncontrado", "Não Encontrado", "Recurso de simulação inexistente")
	}
	return err
}

func webhookError(err error) error {
	if errors.Is(err, simulator.ErrInvalid) {
		return newAPIError(400, "WebhookOperacaoInvalida", "Webhook Inválido", "Chave ou destino de webhook não permitido")
	}
	if errors.Is(err, simulator.ErrNotFound) {
		return newAPIError(404, "WebhookNaoEncontrado", "Webhook Não Encontrado", "Webhook inexistente para o recebedor")
	}
	return err
}
