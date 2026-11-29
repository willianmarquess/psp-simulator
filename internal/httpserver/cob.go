package httpserver

import (
	"context"
	"errors"

	"github.com/gofiber/fiber/v3"

	"github.com/willianmarquess/psp-simulator/internal/cob"
	"github.com/willianmarquess/psp-simulator/internal/pixspec"
)

type CobCreator interface {
	Create(context.Context, string, pixspec.CobSolicitada) (pixspec.CobGerada, error)
}

type CobRequestValidator interface {
	ValidateCobCreate([]byte) (pixspec.CobSolicitada, error)
}

func registerCobRoutes(app *fiber.App, creator CobCreator, validator CobRequestValidator) {
	app.Put("/cob/:txid", createCob(creator, validator))
}

func createCob(creator CobCreator, validator CobRequestValidator) fiber.Handler {
	return func(c fiber.Ctx) error {
		request, err := validator.ValidateCobCreate(c.Body())
		if err != nil {
			return newAPIError(fiber.StatusBadRequest, "RequisicaoInvalida", "Requisição Inválida", "O corpo da requisição não respeita o contrato da API Pix")
		}

		response, err := creator.Create(c.Context(), c.Params("txid"), request)
		if err != nil {
			switch {
			case errors.Is(err, cob.ErrInvalid), errors.Is(err, cob.ErrConflict):
				return newAPIError(fiber.StatusBadRequest, "RequisicaoInvalida", "Requisição Inválida", "Os parâmetros fornecidos não respeitam o contrato da API Pix")
			case errors.Is(err, cob.ErrUnavailable):
				return newAPIError(fiber.StatusServiceUnavailable, "ServicoIndisponivel", "Serviço Indisponível", "O serviço não está disponível no momento")
			default:
				return err
			}
		}

		return c.Status(fiber.StatusCreated).JSON(response)
	}
}
