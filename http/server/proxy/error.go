package proxy

import "fmt"

type ProxyError struct {
	Code     int
	Message  string
	RawError error
}

func (p *ProxyError) Error() string {
	if p.RawError == nil {
		return p.Message
	}

	return fmt.Sprintf("error=%v, message=%v", p.RawError.Error(), p.Message)
}

func (p *ProxyError) WithRawError(err error) *ProxyError {
	p.RawError = err
	return p
}

func NewProxyError(code int, message string) *ProxyError {
	return &ProxyError{
		Code:    code,
		Message: message,
	}
}
