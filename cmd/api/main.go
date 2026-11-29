package main

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"github.com/gofiber/swagger"
	_ "github.com/willianmarquess/psp-simulator/docs"
)

type HealthResponse struct {
	Status string `json: "status" example:"ok"`
}

func main() {
	app := fiber.New(fiber.Config{
		AppName: "PSP Simulator",
	})
	api := app.Group("/api/v1")
	api.Get("/health", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(HealthResponse{
			Status: "ok",
		})
	})
	app.Get("/swagger/*", swagger.HandlerDefault)

	log.Fatal(app.Listen(":8080"))
}
