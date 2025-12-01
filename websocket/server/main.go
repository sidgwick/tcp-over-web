package main

import (
	"context"
	"log"

	fiber "github.com/gofiber/fiber/v2"

	fiber2 "github.com/sidgwick/tcp-over-web/websocket/server/fiber"
)

func main() {
	app := fiber.New()
	ctx := context.Background()
	Router(ctx, app)
	log.Fatal(app.Listen(":3000"))
}

func Router(ctx context.Context, app *fiber.App) {
	proxyWsGroup := app.Group("/proxy")
	fiber2.ProxyWebsocketRegister(ctx, proxyWsGroup)
}
