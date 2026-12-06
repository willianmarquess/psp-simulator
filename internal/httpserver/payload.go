package httpserver

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/willianmarquess/psp-simulator/internal/cob"
	"github.com/willianmarquess/psp-simulator/internal/qrcode"
)

// PayloadReader retrieves a charge using its opaque public location token.
type PayloadReader interface {
	Payload(context.Context, string) ([]byte, error)
}

func registerPayloadRoutes(app *fiber.App, reader PayloadReader, signer *qrcode.Signer) {
	app.Get("/qr-jwks", func(c fiber.Ctx) error {
		c.Set("Cache-Control", "no-store")
		c.Set("Content-Type", "application/json")
		return c.Send(signer.JWKS())
	})
	app.Get("/qr/:token", func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), 5*time.Second)
		defer cancel()
		data, err := reader.Payload(ctx, c.Params("token"))
		if err != nil {
			if errors.Is(err, cob.ErrNotFound) {
				return newAPIError(404, "CobPayloadNaoEncontrado", "Cobrança Não Encontrada", "Location inexistente")
			}
			return err
		}
		var document map[string]json.RawMessage
		if err := json.Unmarshal(data, &document); err != nil {
			return err
		}
		var state struct {
			Status   string `json:"status"`
			Calendar struct {
				Created    time.Time `json:"criacao"`
				Expiration int32     `json:"expiracao"`
			} `json:"calendario"`
		}
		if err := json.Unmarshal(data, &state); err != nil {
			return err
		}
		if state.Status != "ATIVA" || !time.Now().Before(state.Calendar.Created.Add(time.Duration(state.Calendar.Expiration)*time.Second)) {
			return newAPIError(410, "CobPayloadNaoEncontrado", "Cobrança Indisponível", "Cobrança expirada, removida ou concluída")
		}
		for _, field := range []string{"loc", "location", "pixCopiaECola", "pix"} {
			delete(document, field)
		}
		var calendar map[string]json.RawMessage
		if err := json.Unmarshal(document["calendario"], &calendar); err != nil {
			return err
		}
		presented, err := json.Marshal(time.Now().UTC())
		if err != nil {
			return err
		}
		calendar["apresentacao"] = presented
		document["calendario"], err = json.Marshal(calendar)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(document)
		if err != nil {
			return err
		}
		signed, err := signer.Sign(payload)
		if err != nil {
			return err
		}
		c.Set("Content-Type", "application/jose")
		c.Set("Cache-Control", "no-store")
		return c.SendString(signed)
	})
}
