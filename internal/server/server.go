// Package server exposes the MCP streamable HTTP endpoint and health checks.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/SystemFiles/skycast-media/internal/config"
	mcptools "github.com/SystemFiles/skycast-media/internal/mcp"
	"github.com/SystemFiles/skycast-media/internal/stack"
	"github.com/SystemFiles/skycast-media/internal/version"
)

// App is the process HTTP server.
type App struct {
	MCP     *mcp.Server
	Handler http.Handler
	cfg     config.Config
	addr    atomic.Value
}

// Addr is the address ListenAndServe bound, empty until it is listening.
func (a *App) Addr() string {
	v, _ := a.addr.Load().(string)
	return v
}

// New builds the MCP server and the HTTP mux in front of it.
func New(cfg config.Config, stack *stack.Stack) (*App, error) {
	if stack == nil {
		return nil, errors.New("nil app stack")
	}
	s := mcp.NewServer(&mcp.Implementation{
		Name:    "skycast-media-mcp",
		Version: version.Version,
	}, &mcp.ServerOptions{
		Instructions: mcptools.Instructions,
		Logger:       slog.Default(),
	})
	mcptools.Register(s, stack)
	mcpHandler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server {
		return s
	}, &mcp.StreamableHTTPOptions{
		JSONResponse:   true,
		Logger:         slog.Default(),
		SessionTimeout: 30 * time.Minute,
	})
	app := &App{MCP: s, cfg: cfg}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", app.health)
	mux.HandleFunc("GET /readyz", app.health)
	if cfg.InsecureNoAuth {
		mux.Handle("/mcp", mcpHandler)
	} else {
		mux.Handle("/mcp", requireAuth(cfg, mcpHandler))
		if cfg.OAuth.Enabled() {
			prm := protectedResourceMetadata(cfg.OAuth)
			mux.Handle(prmPath, prm)
			mux.Handle(prmPath+"/mcp", prm)
		}
	}
	app.Handler = mux
	return app, nil
}

func (a *App) health(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok\n"))
}

// ListenAndServe serves HTTP until ctx is cancelled.
func (a *App) ListenAndServe(ctx context.Context) error {
	ln, err := net.Listen("tcp", a.cfg.Listen)
	if err != nil {
		return err
	}
	a.addr.Store(ln.Addr().String())
	return a.serve(ctx, ln)
}

func (a *App) serve(ctx context.Context, ln net.Listener) error {
	hs := &http.Server{
		Handler:           a.Handler,
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       2 * time.Minute,
	}
	errCh := make(chan error, 1)
	go func() {
		slog.Info("listening", "addr", ln.Addr().String(), "oauth", a.cfg.OAuth.Enabled())
		errCh <- hs.Serve(ln)
	}()
	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return hs.Shutdown(shutdownCtx)
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

// ServeStdio runs the MCP server on stdin/stdout.
func (a *App) ServeStdio(ctx context.Context) error {
	slog.Info("stdio")
	return a.MCP.Run(ctx, &mcp.StdioTransport{})
}
