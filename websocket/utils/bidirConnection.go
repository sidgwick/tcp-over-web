package utils

import (
	"io"
	"net"
	"os"
	"time"

	"github.com/sidgwick/tcp-over-web/http/utils/logger"
)

// bidirConnection implements the Runner interface
type bidirConnection struct {
	tcpConn        net.Conn
	wsConn         WSConn
	tcpReadTimeout time.Duration
	Target         string
}

// NewBidirConnection to create an object to transfer data between the TCP socket and web connection in bidirectional way
func NewBidirConnection(target string, tcpConn net.Conn, wsConn WSConn, tcpReadTimeout time.Duration) Runner {
	return &bidirConnection{
		Target: target,

		tcpConn:        tcpConn,
		wsConn:         wsConn,
		tcpReadTimeout: tcpReadTimeout,
	}
}

func (b *bidirConnection) sendTCPToWS() {
	defer b.close()
	data := make([]byte, BufferSize)
	for {
		if b.tcpReadTimeout > 0 {
			_ = b.tcpConn.SetReadDeadline(time.Now().Add(b.tcpReadTimeout))
		}

		readSize, err := b.tcpConn.Read(data)
		if err != nil && !os.IsTimeout(err) {
			if err != io.EOF {
				logger.Error().Err(err).Str("target", b.Target).Msgf("TCPToWS - Error while reading from TCP")
			}
			return
		}

		if err := b.wsConn.WriteMessage(BinaryMessage, data[:readSize]); err != nil {
			logger.Error().Err(err).Str("target", b.Target).Msgf("TCPToWS - Error while writing to WS")
			return
		}
	}
}

func (b *bidirConnection) sendWSToTCP() {
	defer b.close()
	data := make([]byte, BufferSize)
	for {
		messageType, wsReader, err := b.wsConn.NextReader()
		if err != nil {
			logger.Error().Err(err).Str("target", b.Target).Msgf("WSToTCP - Error while reading from WS")
			return
		}
		if messageType != BinaryMessage {
			logger.Info().Str("target", b.Target).Msgf("WSToTCP - Got wrong message type from WS: %d", messageType)
			return
		}

		for {
			readSize, err := wsReader.Read(data)
			if err != nil {
				if err != io.EOF {
					logger.Error().Err(err).Str("target", b.Target).Msgf("WSToTCP - Error while reading from WS")
				}
				break
			}

			if _, err := b.tcpConn.Write(data[:readSize]); err != nil {
				logger.Error().Err(err).Str("target", b.Target).Msgf("WSToTCP - Error while writing to TCP: %s")
				return
			}
		}
	}
}

func (b *bidirConnection) Run() error {
	go b.sendTCPToWS()
	b.sendWSToTCP()
	return nil
}

func (b *bidirConnection) close() {
	_ = b.wsConn.WriteControl(CloseMessage, []byte{}, time.Now().Add(time.Second))
	_ = b.wsConn.Close()
	_ = b.tcpConn.Close()
}
