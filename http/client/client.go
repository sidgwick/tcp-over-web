package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"net"
	"os"
	"os/signal"
	"syscall"
	"time"

	yaml "gopkg.in/yaml.v3"

	"github.com/sidgwick/tcp-over-web/http/utils/logger"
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

				_ = serving(ctx, cfg)
				time.Sleep(3 * time.Second)
			}
		}(proxyCfg)
	}

	sig := <-signalChan
	logger.Info().Msgf("signal %v received, shutting down...", sig)
	cancel()
}

func serving(ctx context.Context, cfg *config) error {
	logger.Info().Msgf("proxy client starting")

	l, err := net.Listen("tcp", fmt.Sprintf(":%d", cfg.Port))
	if err != nil {
		logger.Error().Err(err).Msgf("listen failed")
		return err
	}

	logger.Info().Msgf("proxy client listen at :%d", cfg.Port)

	go func() {
		select {
		case <-ctx.Done():
			_ = l.Close()
		}
	}()

	for {
		conn, err := l.Accept()
		if errors.Is(err, net.ErrClosed) {
			logger.Error().Err(err).Msgf("server exited")
			return err
		} else if err != nil {
			logger.Error().Err(err).Msgf("accept failed")
			continue
		}

		g := newAgent(conn, cfg.Url, cfg.Target)
		go g.work()
	}
}
