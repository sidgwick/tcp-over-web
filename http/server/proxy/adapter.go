package proxy

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/spf13/cast"

	"github.com/sidgwick/tcp-over-web/http/utils"
)

var (
	adapters = map[string]*adapter{}
	lock     = sync.Mutex{}
)

type adapter struct {
	id   string
	conn net.Conn
}

func currentAdapters() string {
	result := []string{}

	lock.Lock()
	defer lock.Unlock()

	for k, _ := range adapters {
		result = append(result, k)
	}

	return strings.Join(result, ",")
}

func getAdapter(id string) (*adapter, bool) {
	lock.Lock()
	defer lock.Unlock()

	ad, ok := adapters[id]
	if !ok {
		return nil, false
	}

	return ad, true
}

func deleteAdapter(id string) {
	ad, ok := getAdapter(id)
	if !ok {
		return
	}

	if ad != nil {
		ad.shutdown()
	}

	lock.Lock()
	defer lock.Unlock()
	delete(adapters, id)
}

func newAdapter(id, target string) (*adapter, error) {
	conn, err := net.DialTimeout("tcp", target, time.Second*5)
	if err != nil {
		return nil, fmt.Errorf("dail %s: %w", target, err)
	}

	ad := &adapter{
		id:   id,
		conn: conn,
	}

	lock.Lock()
	defer lock.Unlock()

	adapters[id] = ad
	return ad, nil
}

func (a *adapter) write(c ProxyContext) error {
	raw := c.GetRequestBody()
	if len(raw) == 0 {
		return nil
	}

	_, err := a.conn.Write(raw)
	if err != nil {
		return fmt.Errorf("tcp write data: %w", err)
	}

	return nil
}

func (a *adapter) read(c ProxyContext) error {
	var data []byte
	var err error
	var n int

	buff := make([]byte, utils.BuffSize)
	failed := 0

	for i := 0; i < 100; i++ {
		if failed >= 3 {
			break
		}

		dur := time.Millisecond * 500
		if i == 0 {
			dur = time.Second * 10
		}

		_ = a.conn.SetReadDeadline(time.Now().Add(dur))
		if n, err = a.conn.Read(buff); err == nil {
			data = append(data, buff[0:n]...)
		} else if errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, io.EOF) {
			err = nil
			failed += 1
		} else {
			break
		}
	}

	if len(data) > 0 {
		c.SetResponseHeader("Content-Type", "application/octet-stream")
		c.SetResponseHeader("Content-Length", cast.ToString(len(data)))
		c.SetResponseBody(data)
	}

	return err
}

func (a *adapter) shutdown() {
	_ = a.conn.Close()
}

func isConnReset(err error) bool {
	opErr, ok := err.(*net.OpError)
	if !ok {
		return false
	}

	//if syscallErr, ok := opErr.Err.(poll); ok {
	//	if errno, ok := syscallErr.Err.(syscall.Errno); ok {
	//		// Unix-like: ECONNRESET, Windows: WSAECONNRESET (10054)
	//		return errno == syscall.ECONNRESET || errno == 10054
	//	}
	//}

	// 也可检查错误信息是否包含特定字符串（跨平台兼容性后备）
	if strings.Contains(opErr.Err.Error(), "use of closed network connection") {
		return true
	}

	return false
}
