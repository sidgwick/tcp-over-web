package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/spf13/cast"

	"github.com/sidgwick/tcp-over-web/http/utils"
	"github.com/sidgwick/tcp-over-web/http/utils/logger"
)

type agent struct {
	exit bool

	conn   net.Conn
	id     string
	url    string
	target string
}

func newAgent(conn net.Conn, url, target string) *agent {
	return &agent{
		conn:   conn,
		id:     uuid.New().String()[0:8],
		url:    url,
		target: target,
	}
}

func (a *agent) work() {
	logger.Info().Str("id", a.id).Str("target", a.target).
		Str("remote", a.conn.RemoteAddr().String()).
		Msgf("new connection established")

	var err error
	ctx, cancel := context.WithCancel(context.Background())

	defer func() {
		_ = a.conn.Close()
		logger.Info().
			Str("id", a.id).
			Str("client", a.conn.RemoteAddr().String()).
			Msg("connection closed")
	}()

	if _, err = a.proxy(ctx, utils.Establish, nil); err != nil {
		logger.Error().Err(err).Str("id", a.id).Str("target", a.target).Msg("proxy failed")
		cancel()
		return
	}

	wg := &sync.WaitGroup{}
	wg.Add(2)

	go func() {
		defer wg.Done()
		_ = a.write(ctx)
		a.exit = true
		cancel()
	}()

	go func() {
		defer wg.Done()
		_ = a.read(ctx)
		a.exit = true
		cancel()
	}()

	wg.Wait()

	_, _ = a.proxy(ctx, utils.Goodbye, nil)
	_ = a.conn.Close()
	logger.Info().Str("id", a.id).Str("target", a.target).Msg("connection closed")
}

// read local socket and write to remote server
func (a *agent) read(ctx context.Context) error {
	var err error
	buff := make([]byte, utils.BuffSize)
	n := 0

	for !a.exit {
		_ = a.conn.SetReadDeadline(time.Now().Add(time.Second))
		n, err = a.conn.Read(buff)
		if err != nil {
			if errors.Is(err, os.ErrDeadlineExceeded) {
				continue
			}

			logger.Error().Err(err).Str("id", a.id).Str("target", a.target).Msg("proxy read local failed")
			return err
		}

		_, err = a.proxy(ctx, utils.Write, buff[0:n])
		if err != nil {
			logger.Error().Err(err).Str("id", a.id).Str("target", a.target).Msg("proxy write remote failed")
			return err
		}
	}

	return nil
}

// read remote server and write to local socket
func (a *agent) write(ctx context.Context) error {
	for !a.exit {
		raw, err := a.proxy(ctx, utils.Read, nil)
		if err != nil {
			logger.Error().Err(err).Str("id", a.id).Str("target", a.target).Msg("proxy failed")
			return err
		}

		if len(raw) <= 0 {
			continue
		}

		_, err = a.conn.Write(raw)
		if err != nil {
			logger.Error().Err(err).Str("id", a.id).Str("target", a.target).Msg("tcp write data failed")
			return err
		}

		logger.Debug().Str("id", a.id).Str("target", a.target).Msgf("received %d bytes", len(raw))
	}

	return nil
}

func (a *agent) proxy(ctx context.Context, action string, data []byte) ([]byte, error) {
	logger.Info().Str("id", a.id).Str("target", a.target).Msgf("proxy http req, action=%v", action)

	var reader io.Reader
	if len(data) > 0 {
		logger.Debug().Str("id", a.id).Str("target", a.target).Msgf("send %d bytes", len(data))
		reader = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, a.url, reader)
	if err != nil {
		logger.Debug().Err(err).Str("id", a.id).Str("target", a.target).Msgf("new http request: %v", err)
		return nil, err
	}

	req.Header.Set("Proxy-Id", a.id)
	req.Header.Set("Proxy-Target", a.target)
	req.Header.Set("Proxy-Action", action)
	req.Header.Set("api_key", "5e31284c49d4bd203e17391d612cae6fca071eab")

	//{
	//	dump, _ := httputil.DumpRequest(req, false)
	//	logger.Trace().Msgf("http request dump:\n========\n%v\n", string(dump))
	//}

	var retry bool
	var resp *http.Response
	retryTimes := 5
	for retryTimes > 0 {
		retryTimes -= 1

		resp, retry, err = a.doHttpRequest(ctx, req)
		defer func() {
			if resp != nil {
				_ = resp.Body.Close()
			}
		}()

		// break	retry == false && err == nil
		// return	retry == false && err != nil
		// continue	retry == true && err == nil
		// continue	retry == true && err != nil
		if retry == false {
			if err == nil {
				break
			} else {
				logger.Debug().Err(err).Str("id", a.id).Str("target", a.target).Msgf("http request result: retry=%v, err=%v", retry, err)
				return nil, err
			}
		}

		logger.Debug().Err(err).Str("id", a.id).Str("target", a.target).Msgf("http request result: retry=%v, err=%v", retry, err)

		msg := fmt.Sprintf("do http request failed, error=%v", err)
		if resp != nil {
			msg = fmt.Sprintf("do http request failed, status=%v error=%v", resp.StatusCode, err)
		}

		if retryTimes == 0 {
			logger.Debug().Err(err).Str("id", a.id).Str("target", a.target).Msg(msg)
			return nil, errors.New(msg)
		}

		logger.Info().Err(err).Str("id", a.id).Str("target", a.target).Msgf("retrying: %v", msg)
	}

	status := cast.ToInt64(resp.Header.Get("Proxy-Status"))
	if status != 0 {
		msg := resp.Header.Get("Proxy-Message")

		_msg := fmt.Sprintf("proxy server error, status=%v, message=%v", status, msg)
		return nil, errors.New(_msg)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		logger.Debug().Err(err).Str("id", a.id).Str("target", a.target).Msgf("read response body: %v", err)
		return nil, err
	}

	return raw, nil
}

func (a *agent) doHttpRequest(ctx context.Context, req *http.Request) (*http.Response, bool, error) {
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return nil, true, err
		}

		if errors.Is(err, io.EOF) {
			return nil, false, err
		}

		return nil, false, err
	}

	if resp.StatusCode == http.StatusOK {
		return resp, false, nil
	}

	return resp, true, nil
}
