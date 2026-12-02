package main

import (
	"context"
	"flag"
	"fmt"
	"github.com/FIXUAI/h5ai/internal/config"
	"github.com/FIXUAI/h5ai/internal/server"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

var version = "dev"

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "h5ai:", err)
		os.Exit(1)
	}
}
func run() error {
	cfg := config.Defaults()
	var proxies string
	var showVersion bool
	flag.StringVar(&cfg.Root, "root", "", "dedicated directory to share (required)")
	flag.StringVar(&cfg.Listen, "listen", cfg.Listen, "listen address")
	flag.StringVar(&cfg.Origin, "origin", "", "public origin, e.g. https://files.example.com")
	flag.StringVar(&cfg.Title, "title", cfg.Title, "site title")
	flag.StringVar(&proxies, "trusted-proxies", "", "comma-separated immediate proxy CIDRs (never 0.0.0.0/0)")
	flag.StringVar(&cfg.IPHeader, "ip-header", cfg.IPHeader, "normalized single-IP header: X-Real-IP or CF-Connecting-IP")
	flag.IntVar(&cfg.MaxEntries, "max-entries", cfg.MaxEntries, "maximum scanned entries per directory")
	flag.IntVar(&cfg.MaxConnections, "max-connections", cfg.MaxConnections, "maximum accepted connections")
	flag.IntVar(&cfg.MaxDownloads, "max-downloads", cfg.MaxDownloads, "maximum simultaneous file transfers")
	flag.BoolVar(&showVersion, "version", false, "show version")
	flag.Parse()
	if showVersion {
		fmt.Println(version)
		return nil
	}
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments")
	}
	var err error
	cfg.TrustedProxies, err = config.ParseProxies(proxies)
	if err != nil {
		return err
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	app, err := server.New(cfg, logger, nil)
	if err != nil {
		return err
	}
	defer app.Close()
	listener, err := net.Listen("tcp", cfg.Listen)
	if err != nil {
		return err
	}
	httpServer := &http.Server{Handler: app, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 32 * 1024}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger.Info("started", "version", version, "listen", cfg.Listen, "mode", "read-only")
	serving := make(chan error, 1)
	go func() { serving <- httpServer.Serve(server.LimitListener(listener, cfg.MaxConnections)) }()
	select {
	case err = <-serving:
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if shutdownErr := httpServer.Shutdown(shutdown); shutdownErr != nil {
			logger.Error("forced shutdown", "error", shutdownErr)
			httpServer.Close()
		}
		err = <-serving
	}

	if err == http.ErrServerClosed {
		return nil
	}
	return err
}
