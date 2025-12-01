package fiber

import (
	"context"
	"strings"

	fiber "github.com/gofiber/fiber/v2"

	"github.com/sidgwick/tcp-over-web/http/server/proxy"
)

func ProxyHandler(c *fiber.Ctx) error {
	ctx := FiberContextToProxyContext(c)
	return proxy.ProxyHandler(ctx)
}

type fiberContext struct {
	FiberContext *fiber.Ctx
}

func (f *fiberContext) SetResponseBody(data []byte) {
	response := f.FiberContext.Response()
	response.SetBodyRaw(data)
}

func (f *fiberContext) GetRequestBody() []byte {
	return f.FiberContext.Request().Body()
}

func (f *fiberContext) SetResponseStatus(ok int) {
	f.FiberContext.Status(ok)
}

func (f *fiberContext) Context() context.Context {
	return f.FiberContext.Context()
}

func (f *fiberContext) SetResponseHeader(key string, value string) {
	f.FiberContext.Response().Header.Set(key, value)
}

func (f *fiberContext) GetRequestHeader(key string) string {
	return strings.Clone(f.FiberContext.Get(key))
}

func FiberContextToProxyContext(c *fiber.Ctx) proxy.ProxyContext {
	return &fiberContext{FiberContext: c}
}
