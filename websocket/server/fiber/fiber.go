package fiber

import (
	"context"
	"net"
	"strings"

	"github.com/gofiber/contrib/websocket"
	fiber "github.com/gofiber/fiber/v2"

	"github.com/sidgwick/tcp-over-web/http/utils/logger"
	"github.com/sidgwick/tcp-over-web/websocket/utils"
)

func ProxyWebsocketRegister(ctx context.Context, app fiber.Router) {
	app.Use("/ws", func(c *fiber.Ctx) error {
		// IsWebSocketUpgrade returns true if the client
		// requested upgrade to the WebSocket protocol.
		if websocket.IsWebSocketUpgrade(c) {
			target := strings.Clone(c.Get("Proxy-Target"))

			c.Locals("proxy-target", target)
			return c.Next()
		}

		return fiber.ErrUpgradeRequired
	})

	app.Get("/ws/:id", websocket.New(func(c *websocket.Conn) {
		target := c.Locals("proxy-target").(string)

		tcpConn, err := net.Dial("tcp", target)
		if err != nil {
			_ = c.Close()
			logger.Error().Err(err).Msgf("Error while dialing %s: %s", target, err)
			return
		}

		logger.Info().Msgf("Connected to TCP: %s", target)
		_ = utils.NewBidirConnection("", tcpConn, c, 0).Run()
		logger.Info().Msgf("Client disconnected", target)
	}))
}
