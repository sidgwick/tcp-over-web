package utils

import (
	"io"
	"time"
)

// The message types are defined in RFC 6455, section 11.8.
const (
	TextMessage   = 1
	BinaryMessage = 2
	CloseMessage  = 8
	PingMessage   = 9
	PongMessage   = 10
)

const (
	// BufferSize is the size of the intermediate buffer for network packets
	BufferSize = 1024
)

// Runner defines a basic interface with only a Run() function
type Runner interface {
	Run() error
}

type WSConn interface {
	WriteMessage(messageType int, data []byte) error
	NextReader() (messageType int, r io.Reader, err error)
	WriteControl(messageType int, data []byte, deadline time.Time) error
	Close() error
}
