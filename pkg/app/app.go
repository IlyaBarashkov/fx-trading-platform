package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"time"
)

// Config describes how a service process runs.
type Config struct {
	// Name is the service name used in logs.
	Name string
	// OpsAddr is the listen address of the operational HTTP server
	// (health probes now, metrics and pprof later).
	OpsAddr string
	// ShutdownTimeout bounds graceful shutdown. Zero means 10 seconds.
	ShutdownTimeout time.Duration
	// Routes, if set, registers extra handlers on the same server next to
	// the health probes. Small tools use it to serve their API without a
	// second listener; services with a gRPC API leave it nil.
	Routes func(mux *http.ServeMux)
}

const defaultShutdownTimeout = 10 * time.Second

// Run serves the operational HTTP endpoints until ctx is canceled and then
// shuts the server down gracefully. It returns nil on a clean shutdown.
func Run(ctx context.Context, cfg Config, logger *slog.Logger) error {
	var lc net.ListenConfig
	lis, err := lc.Listen(ctx, "tcp", cfg.OpsAddr)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", cfg.OpsAddr, err)
	}
	return serve(ctx, cfg, logger, lis)
}

func serve(ctx context.Context, cfg Config, logger *slog.Logger, lis net.Listener) error {
	srv := &http.Server{
		Handler:           opsHandler(cfg.Routes),
		ReadHeaderTimeout: 5 * time.Second,
		BaseContext:       func(net.Listener) context.Context { return ctx },
	}

	errCh := make(chan error, 1)
	go func() {
		logger.InfoContext(ctx, "service started", slog.String("service", cfg.Name), slog.String("ops_addr", lis.Addr().String()))
		errCh <- srv.Serve(lis)
	}()

	select {
	case err := <-errCh:
		return fmt.Errorf("ops server: %w", err)
	case <-ctx.Done():
	}

	timeout := cfg.ShutdownTimeout
	if timeout == 0 {
		timeout = defaultShutdownTimeout
	}
	// The parent context is already canceled, so shutdown gets a fresh one.
	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), timeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown ops server: %w", err)
	}
	if err := <-errCh; err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("ops server: %w", err)
	}
	logger.InfoContext(shutdownCtx, "service stopped", slog.String("service", cfg.Name))
	return nil
}

func opsHandler(routes func(*http.ServeMux)) http.Handler {
	mux := http.NewServeMux()
	if routes != nil {
		routes(mux)
	}
	ok := func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write([]byte("ok"))
	}
	mux.HandleFunc("GET /healthz", ok)
	mux.HandleFunc("GET /readyz", ok)
	return mux
}

// Env returns the value of the environment variable key, or def if it is unset or empty.
func Env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
