package proxy

import (
	"fmt"
	"net/http"

	"github.com/spf13/cast"

	"github.com/sidgwick/tcp-over-web/http/utils"
)

func ProxyHandler(c ProxyContext) error {
	id := c.GetRequestHeader("Proxy-Id")
	action := c.GetRequestHeader("Proxy-Action")
	target := c.GetRequestHeader("Proxy-Target")

	// logger.Info().Str("id", id).Msgf("proxy manager process request")
	setProxyResponseHeader(c, "Proxy-XID", id)

	if id == "" || target == "" {
		proxyResponse(c, 100, "请求参数错误")
		return nil
	}

	pm := NewProxyManager(id, action, target)
	err := pm.Process(c)
	if err == nil {
		proxyResponse(c, 0, "OK")
		return nil
	}

	if pe, ok := err.(*ProxyError); ok {
		proxyResponse(c, pe.Code, pe.Message)
		return nil
	}

	proxyResponse(c, -1, "unknown error")
	return nil
}

type ProxyManager struct {
	Id     string
	Action string
	Target string
}

func NewProxyManager(id string, action string, target string) *ProxyManager {
	return &ProxyManager{
		Id:     id,
		Action: action,
		Target: target,
	}
}

func (m *ProxyManager) Process(c ProxyContext) error {
	switch m.Action {
	case utils.Establish:
		return m.handleEstablish(c)
	case utils.Read:
		return m.handleRead(c)
	case utils.Write:
		return m.handleWrite(c)
	case utils.Goodbye:
		return m.handleGoodbye(c)
	default:
		return NewProxyError(105, "未知请求方法")
	}
}

func (m *ProxyManager) handleEstablish(c ProxyContext) error {
	_, err := newAdapter(m.Id, m.Target)
	if err != nil {
		return NewProxyError(101, "创建 adapter 失败").WithRawError(err)
	}

	return nil
}

func (m *ProxyManager) handleRead(c ProxyContext) error {
	id := m.Id

	ad, ok := getAdapter(id)
	if !ok || ad == nil {
		return NewProxyError(102, fmt.Sprintf("read 找不到 adapter, id=%v, ok=%v, ad=%v, current=%v", id, ok, ad, currentAdapters()))
	}

	err := ad.read(c)
	if err != nil {
		return NewProxyError(103, "读目标 socket 失败").WithRawError(err)
	}

	return nil
}

func (m *ProxyManager) handleWrite(c ProxyContext) error {
	id := m.Id

	ad, ok := getAdapter(id)
	if !ok || ad == nil {
		return NewProxyError(102, fmt.Sprintf("write 找不到 adapter, id=%v, ok=%v, ad=%v, ccurrent=%v", id, ok, ad, currentAdapters()))
	}

	err := ad.write(c)
	if err != nil {
		return NewProxyError(104, "写目标 socket 失败").WithRawError(err)
	}

	return nil
}

func (m *ProxyManager) handleGoodbye(c ProxyContext) error {
	deleteAdapter(m.Id)
	c.SetResponseStatus(http.StatusOK)
	return nil
}

func proxyResponse(c ProxyContext, code int, message string) {
	setProxyResponseHeader(c, "Proxy-Status", cast.ToString(code))
	setProxyResponseHeader(c, "Proxy-Message", message)
}

func setProxyResponseHeader(c ProxyContext, key, value string) {
	c.SetResponseHeader(key, value)
}
