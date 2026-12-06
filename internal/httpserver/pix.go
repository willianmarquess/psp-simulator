package httpserver

import (
	"encoding/json"
	"errors"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/willianmarquess/psp-simulator/internal/identity"
	"github.com/willianmarquess/psp-simulator/internal/pix"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

func registerPixRoutes(app *fiber.App, service *pix.Service, clients []identity.Client) {
	app.Use("/pix", authenticate(clients, "pix"))
	app.Get("/pix", func(c fiber.Ctx) error {
		filter, err := pixFilter(c)
		if err != nil {
			return pixError(pix.ErrInvalid, "PixConsultaInvalida")
		}
		response, err := service.List(c.Context(), filter)
		if err != nil {
			return pixError(err, "PixConsultaInvalida")
		}
		return c.JSON(response)
	})
	app.Get("/pix/:e2eid", func(c fiber.Ctx) error {
		response, err := service.Get(c.Context(), c.Params("e2eid"))
		if err != nil {
			return pixError(err, "PixConsultaInvalida")
		}
		return c.JSON(response)
	})
	app.Put("/pix/:e2eid/devolucao/:id", func(c fiber.Ctx) error {
		var request pixspec.DevolucaoSolicitada
		if err := json.Unmarshal(c.Body(), &request); err != nil {
			return pixError(pix.ErrInvalid, "PixDevolucaoInvalida")
		}
		response, err := service.Refund(c.Context(), c.Params("e2eid"), c.Params("id"), request)
		if err != nil {
			return pixError(err, "PixDevolucaoInvalida")
		}
		return c.Status(201).JSON(response)
	})
	app.Get("/pix/:e2eid/devolucao/:id", func(c fiber.Ctx) error {
		response, err := service.GetRefund(c.Context(), c.Params("e2eid"), c.Params("id"))
		if err != nil {
			return pixError(err, "PixDevolucaoInvalida")
		}
		return c.JSON(response)
	})
	app.Use("/simulator", authenticate(clients, "simulator"))
	app.Post("/simulator/pix", func(c fiber.Ctx) error {
		var request pix.Receipt
		if err := json.Unmarshal(c.Body(), &request); err != nil {
			return pixError(pix.ErrInvalid, "RequisicaoInvalida")
		}
		response, err := service.Receive(c.Context(), request)
		if err != nil {
			return pixError(err, "RequisicaoInvalida")
		}
		return c.Status(201).JSON(response)
	})
	app.Patch("/simulator/pix/:e2eid/devolucao/:id", func(c fiber.Ctx) error {
		var request struct {
			Status string `json:"status"`
		}
		if err := json.Unmarshal(c.Body(), &request); err != nil {
			return pixError(pix.ErrInvalid, "RequisicaoInvalida")
		}
		response, err := service.CompleteRefund(c.Context(), c.Params("e2eid"), c.Params("id"), request.Status)
		if err != nil {
			return pixError(err, "RequisicaoInvalida")
		}
		return c.JSON(response)
	})
}

func pixError(err error, kind string) error {
	switch {
	case errors.Is(err, pix.ErrInvalid):
		return newAPIError(400, kind, "Operação Inválida", "A operação não respeita as regras do Pix")
	case errors.Is(err, pix.ErrNotFound):
		return newAPIError(404, "PixNaoEncontrado", "Pix Não Encontrado", "Pix inexistente para o recebedor")
	case errors.Is(err, pix.ErrRefundNotFound):
		return newAPIError(404, "PixDevolucaoNaoEncontrada", "Devolução Não Encontrada", "Devolução inexistente para o recebedor")
	case errors.Is(err, pix.ErrUnavailable):
		return newAPIError(503, "ServicoIndisponivel", "Serviço Indisponível", "O serviço não está disponível no momento")
	default:
		return err
	}
}

func pixFilter(c fiber.Ctx) (pix.Filter, error) {
	start, err := time.Parse(time.RFC3339, c.Query("inicio"))
	if err != nil {
		return pix.Filter{}, err
	}
	end, err := time.Parse(time.RFC3339, c.Query("fim"))
	if err != nil {
		return pix.Filter{}, err
	}
	p := pixspec.ParametrosConsultaPix{Inicio: start, Fim: end, Paginacao: pixspec.Paginacao{ItensPorPagina: 100}}
	for name, target := range map[string]**string{"cpf": &p.Cpf, "cnpj": &p.Cnpj, "txid": &p.Txid} {
		if c.Request().URI().QueryArgs().Has(name) {
			value := c.Query(name)
			*target = &value
		}
	}
	for name, target := range map[string]**bool{"txIdPresente": &p.TxIdPresente, "devolucaoPresente": &p.DevolucaoPresente, "finalidadeMED": &p.FinalidadeMED} {
		if c.Request().URI().QueryArgs().Has(name) {
			raw := c.Query(name)
			if raw != "true" && raw != "false" {
				return pix.Filter{}, pix.ErrInvalid
			}
			value := raw == "true"
			*target = &value
		}
	}
	for name, target := range map[string]*int{"paginacao.paginaAtual": &p.Paginacao.PaginaAtual, "paginacao.itensPorPagina": &p.Paginacao.ItensPorPagina} {
		if c.Request().URI().QueryArgs().Has(name) {
			value, err := strconv.ParseInt(c.Query(name), 10, 32)
			if err != nil {
				return pix.Filter{}, err
			}
			*target = int(value)
		}
	}
	return pix.Filter{Parameters: p}, nil
}
