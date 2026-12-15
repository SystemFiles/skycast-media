package main

import (
	"context"
	"errors"
	"flag"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/SystemFiles/skycast-media/internal/config"
	"github.com/SystemFiles/skycast-media/internal/server"
	"github.com/SystemFiles/skycast-media/internal/stack"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		slog.Error("exit", "err", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	cfg, err := config.Load(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}
		return err
	}
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: cfg.LogLevel})))
	if cfg.InsecureNoAuth && !cfg.Stdio {
		slog.Warn("MCP bearer auth is disabled")
	}
	app, err := server.New(cfg, stack.New(cfg))
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	if cfg.Stdio {
		return app.ServeStdio(ctx)
	}
	return app.ListenAndServe(ctx)
}
