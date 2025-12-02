package main

import (
	"context"
	"flag"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gorilla/websocket"
	yaml "gopkg.in/yaml.v3"

	"github.com/sidgwick/tcp-over-web/http/utils/logger"
	"github.com/sidgwick/tcp-over-web/websocket/utils"
)

type config struct {
	Port   int    `yaml:"port"`
	Url    string `yaml:"url"`
	Target string `yaml:"target"`
}

type clientConfig struct {
	Url       string    `yaml:"url"`
	ProxyList []*config `yaml:"proxy_list"`
}

func main() {
	configFile := flag.String("config", "config", "configuration files")
	flag.Parse()

	file, err := os.ReadFile(*configFile)
	if err != nil {
		panic(err)
	}

	var appCfg *clientConfig
	err = yaml.Unmarshal(file, &appCfg)
	if err != nil {
		panic(err)
	}

	logger.InitLogger()

	signalChan := make(chan os.Signal, 1)
	signal.Notify(signalChan, syscall.SIGINT, syscall.SIGTERM)

	ctx, cancel := context.WithCancel(context.Background())

	for _, proxyCfg := range appCfg.ProxyList {
		go func(cfg *config) {
			for {
				if cfg.Url == "" {
					cfg.Url = appCfg.Url
				}

				err = serving(ctx, cfg)
				logger.Error().Err(err).Str("target", cfg.Target).Msgf("local proxy server exited")

				time.Sleep(3 * time.Second)
			}
		}(proxyCfg)
	}

	sig := <-signalChan
	logger.Info().Msgf("signal %v received, shutting down...", sig)
	cancel()
}

func serving(ctx context.Context, cfg *config) error {
	logger.Info().Str("target", cfg.Target).Msgf("proxy client starting")

	wsServer := cfg.Url
	tcpConnection, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		return err
	}

	defer func() {
		_ = tcpConnection.Close()
	}()

	logger.Info().Str("target", cfg.Target).Msgf("proxy client listen at :%d", cfg.Port)

	for {
		tcpConn, err := tcpConnection.Accept()
		if err != nil {
			logger.Error().Err(err).Str("target", cfg.Target).Msgf("Error: could not accept the connection")
			continue
		}

		wsConn, err := createWsConnection(wsServer, cfg.Target, tcpConn.RemoteAddr().String())
		if err != nil || wsConn == nil {
			logger.Error().Err(err).Str("target", cfg.Target).Msgf("%s - Error while dialing %s", tcpConn.RemoteAddr(), wsServer)
			_ = tcpConn.Close()
			continue
		}

		b := utils.NewBidirConnection(cfg.Target, tcpConn, wsConn, time.Second*10)
		go func() {
			_ = b.Run()
		}()
	}
}

func createWsConnection(proxyServerUrl, targetServer, localRemoteAddr string) (wsConn *websocket.Conn, err error) {
	for {
		var wsURL string
		wsURL, err = toWsURL(proxyServerUrl)
		if err != nil {
			return
		}

		logger.Info().Str("target", targetServer).Msgf("%s - Connecting to %s", localRemoteAddr, wsURL)
		var httpResponse *http.Response

		headers := http.Header{}
		headers.Set("Proxy-Target", targetServer)

		wsConn, httpResponse, err = websocket.DefaultDialer.Dial(wsURL, headers)
		if httpResponse != nil {
			switch httpResponse.StatusCode {
			case http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther, http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
				proxyServerUrl = httpResponse.Header.Get("Location")
				logger.Info().Str("target", targetServer).Msgf("%s - Redirect to %s", localRemoteAddr, proxyServerUrl)
				continue
			}
		}
		return
	}
}

func toWsURL(asString string) (string, error) {
	asURL, err := url.Parse(asString)
	if err != nil {
		return asString, err
	}

	switch asURL.Scheme {
	case "http":
		asURL.Scheme = "ws"
	case "https":
		asURL.Scheme = "wss"
	}
	return asURL.String(), nil
}
