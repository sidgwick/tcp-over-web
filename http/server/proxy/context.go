package proxy

import "context"

type ProxyContext interface {
	Context() context.Context
	GetRequestBody() []byte
	GetRequestHeader(s string) string
	SetResponseHeader(key string, value string)
	SetResponseStatus(ok int)
	SetResponseBody(data []byte)
}
