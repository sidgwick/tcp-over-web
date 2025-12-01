package main

import (
	"fmt"

	fiber "github.com/gofiber/fiber/v2"

	fiber2 "github.com/sidgwick/tcp-over-web/http/server/fiber"
	"github.com/sidgwick/tcp-over-web/http/utils/logger"
)

func Router(app *fiber.App) {
	orderbook := app.Group("/orderbook")
	orderbook.Post("/proxy", fiber2.ProxyHandler)
}

func main() {
	logger.InitLogger()

	app := fiber.New(fiber.Config{
		DisableStartupMessage: false,
	})

	Router(app)

	err := app.Listen("127.0.0.1:8080")
	if err != nil {
		panic(fmt.Sprintf("Failed to listen: %v", err))
	}
}
