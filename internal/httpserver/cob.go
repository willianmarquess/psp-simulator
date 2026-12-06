package httpserver

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/gofiber/fiber/v3"

	"github.com/willianmarquess/psp-simulator/internal/cob"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

type CobCreator interface {
	Create(context.Context, string, pixspec.CobSolicitada) (pixspec.CobGerada, error)
}

type CobGenerator interface {
	CreateGenerated(context.Context, pixspec.CobSolicitada) (pixspec.CobGerada, error)
}

type CobReader interface {
	Get(context.Context, string, *pixspec.Revisao) (pixspec.CobCompleta, error)
}

type CobReviser interface {
	Revise(context.Context, string, pixspec.CobRevisada) (pixspec.CobGerada, error)
}

type CobLister interface {
	List(context.Context, cob.ListFilter) (pixspec.CobsConsultadas, error)
}

type CobRequestValidator interface {
	ValidateCobCreate([]byte) (pixspec.CobSolicitada, error)
	ValidateCobGenerate([]byte) (pixspec.CobSolicitada, error)
	ValidateCobRevise([]byte) (pixspec.CobRevisada, error)
}

func registerCobRoutes(app *fiber.App, creator CobCreator, generator CobGenerator, reader CobReader, reviser CobReviser, lister CobLister, validator CobRequestValidator) {
	app.Put("/cob/:txid", createCob(creator, validator))
	app.Post("/cob", createGeneratedCob(generator, validator))
	app.Get("/cob", listCob(lister))
	app.Get("/cob/:txid", getCob(reader))
	app.Patch("/cob/:txid", reviseCob(reviser, validator))
}

func listCob(lister CobLister) fiber.Handler {
	return func(c fiber.Ctx) error {
		filter, err := cobListFilter(c)
		if err != nil {
			return newAPIError(fiber.StatusBadRequest, "CobConsultaInvalida", "Consulta de Cobrança Inválida", "Os parâmetros de consulta não respeitam o contrato da API Pix")
		}
		response, err := lister.List(c.Context(), filter)
		if err != nil {
			switch {
			case errors.Is(err, cob.ErrInvalid):
				return newAPIError(fiber.StatusBadRequest, "CobConsultaInvalida", "Consulta de Cobrança Inválida", "Os parâmetros de consulta não respeitam o contrato da API Pix")
			case errors.Is(err, cob.ErrUnavailable):
				return newAPIError(fiber.StatusServiceUnavailable, "ServicoIndisponivel", "Serviço Indisponível", "O serviço não está disponível no momento")
			default:
				return err
			}
		}
		return c.JSON(response)
	}
}

func cobListFilter(c fiber.Ctx) (cob.ListFilter, error) {
	start, err := time.Parse(time.RFC3339, c.Query("inicio"))
	if err != nil {
		return cob.ListFilter{}, err
	}
	end, err := time.Parse(time.RFC3339, c.Query("fim"))
	if err != nil {
		return cob.ListFilter{}, err
	}
	filter := cob.ListFilter{Start: start, End: end, PageSize: 100}
	if c.Request().URI().QueryArgs().Has("cpf") {
		value := c.Query("cpf")
		filter.CPF = &value
	}
	if c.Request().URI().QueryArgs().Has("cnpj") {
		value := c.Query("cnpj")
		filter.CNPJ = &value
	}
	if c.Request().URI().QueryArgs().Has("locationPresente") {
		raw := c.Query("locationPresente")
		if raw != "true" && raw != "false" {
			return cob.ListFilter{}, errors.New("invalid location presence filter")
		}
		value := raw == "true"
		filter.LocationPresent = &value
	}
	if c.Request().URI().QueryArgs().Has("status") {
		value := c.Query("status")
		filter.Status = &value
	}
	if c.Request().URI().QueryArgs().Has("paginacao.paginaAtual") {
		value, err := strconv.ParseInt(c.Query("paginacao.paginaAtual"), 10, 32)
		if err != nil {
			return cob.ListFilter{}, err
		}
		filter.Page = int32(value)
	}
	if c.Request().URI().QueryArgs().Has("paginacao.itensPorPagina") {
		value, err := strconv.ParseInt(c.Query("paginacao.itensPorPagina"), 10, 32)
		if err != nil {
			return cob.ListFilter{}, err
		}
		filter.PageSize = int32(value)
	}
	return filter, nil
}

func createGeneratedCob(generator CobGenerator, validator CobRequestValidator) fiber.Handler {
	return func(c fiber.Ctx) error {
		request, err := validator.ValidateCobGenerate(c.Body())
		if err != nil {
			return newAPIError(fiber.StatusBadRequest, "CobOperacaoInvalida", "Requisição Inválida", "O corpo da requisição não respeita o contrato da API Pix")
		}

		response, err := generator.CreateGenerated(c.Context(), request)
		if err != nil {
			switch {
			case errors.Is(err, cob.ErrInvalid):
				return newAPIError(fiber.StatusBadRequest, "CobOperacaoInvalida", "Requisição Inválida", "Os dados fornecidos não respeitam o contrato da API Pix")
			case errors.Is(err, cob.ErrUnavailable):
				return newAPIError(fiber.StatusServiceUnavailable, "ServicoIndisponivel", "Serviço Indisponível", "O serviço não está disponível no momento")
			default:
				return err
			}
		}

		return c.Status(fiber.StatusCreated).JSON(response)
	}
}

func reviseCob(reviser CobReviser, validator CobRequestValidator) fiber.Handler {
	return func(c fiber.Ctx) error {
		request, err := validator.ValidateCobRevise(c.Body())
		if err != nil {
			return newAPIError(fiber.StatusBadRequest, "CobOperacaoInvalida", "Operação Inválida", "O corpo da revisão não respeita o contrato da API Pix")
		}

		response, err := reviser.Revise(c.Context(), c.Params("txid"), request)
		if err != nil {
			switch {
			case errors.Is(err, cob.ErrInvalid):
				return newAPIError(fiber.StatusBadRequest, "CobOperacaoInvalida", "Operação Inválida", "A revisão não respeita as regras da cobrança")
			case errors.Is(err, cob.ErrNotFound):
				return newAPIError(fiber.StatusNotFound, "CobNaoEncontrado", "Cobrança Não Encontrada", "Cobrança não encontrada para o txid informado")
			case errors.Is(err, cob.ErrUnavailable):
				return newAPIError(fiber.StatusServiceUnavailable, "ServicoIndisponivel", "Serviço Indisponível", "O serviço não está disponível no momento")
			default:
				return err
			}
		}

		return c.JSON(response)
	}
}

func createCob(creator CobCreator, validator CobRequestValidator) fiber.Handler {
	return func(c fiber.Ctx) error {
		request, err := validator.ValidateCobCreate(c.Body())
		if err != nil {
			return newAPIError(fiber.StatusBadRequest, "CobOperacaoInvalida", "Requisição Inválida", "O corpo da requisição não respeita o contrato da API Pix")
		}

		response, err := creator.Create(c.Context(), c.Params("txid"), request)
		if err != nil {
			switch {
			case errors.Is(err, cob.ErrInvalid), errors.Is(err, cob.ErrConflict):
				return newAPIError(fiber.StatusBadRequest, "CobOperacaoInvalida", "Requisição Inválida", "Os parâmetros fornecidos não respeitam o contrato da API Pix")
			case errors.Is(err, cob.ErrUnavailable):
				return newAPIError(fiber.StatusServiceUnavailable, "ServicoIndisponivel", "Serviço Indisponível", "O serviço não está disponível no momento")
			default:
				return err
			}
		}

		return c.Status(fiber.StatusCreated).JSON(response)
	}
}

func getCob(reader CobReader) fiber.Handler {
	return func(c fiber.Ctx) error {
		var revision *pixspec.Revisao
		if c.Request().URI().QueryArgs().Has("revisao") {
			value, err := strconv.ParseInt(c.Query("revisao"), 10, 32)
			if err != nil || value < 0 {
				return newAPIError(fiber.StatusBadRequest, "CobConsultaInvalida", "Consulta de Cobrança Inválida", "O parâmetro revisao não respeita o contrato da API Pix")
			}
			parsed := pixspec.Revisao(value)
			revision = &parsed
		}

		response, err := reader.Get(c.Context(), c.Params("txid"), revision)
		if err != nil {
			switch {
			case errors.Is(err, cob.ErrRevisionNotFound):
				return newAPIError(fiber.StatusBadRequest, "CobConsultaInvalida", "Consulta de Cobrança Inválida", "A revisão informada não existe para a cobrança")
			case errors.Is(err, cob.ErrNotFound):
				return newAPIError(fiber.StatusNotFound, "CobNaoEncontrado", "Cobrança Não Encontrada", "Cobrança não encontrada para o txid informado")
			case errors.Is(err, cob.ErrUnavailable):
				return newAPIError(fiber.StatusServiceUnavailable, "ServicoIndisponivel", "Serviço Indisponível", "O serviço não está disponível no momento")
			default:
				return err
			}
		}

		return c.JSON(response)
	}
}
