package httpserver

import (
	"context"
	"strings"
	"time"

	"github.com/gofiber/fiber/v3"
	"github.com/willianmarquess/psp-simulator/internal/identity"
)

func authenticate(clients []identity.Client, family string) fiber.Handler {
	return func(c fiber.Ctx) error {
		token, found := strings.CutPrefix(c.Get("Authorization"), "Bearer ")
		client, ok := identity.Authenticate(clients, token)
		if !found || !ok {
			c.Set("WWW-Authenticate", "Bearer")
			return newAPIError(401, "NaoAutorizado", "Não Autorizado", "Credencial de simulação ausente ou inválida")
		}
		scope := family + ".write"
		if c.Method() == fiber.MethodGet {
			scope = family + ".read"
		}
		if family == "simulator" {
			scope = "simulator.write"
		}
		if !client.Allows(scope) {
			return newAPIError(403, "AcessoNegado", "Acesso Negado", "Escopo insuficiente")
		}
		ctx, cancel := context.WithTimeout(identity.WithClient(c.Context(), client), 5*time.Second)
		defer cancel()
		c.SetContext(ctx)
		return c.Next()
	}
}
