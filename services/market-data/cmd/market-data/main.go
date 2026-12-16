// Command market-data runs the market-data service.
//
// Ingests FX quotes over WebSocket and streams them to subscribers over gRPC.
package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/IlyaBarashkov/fx-trading-platform/pkg/app"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With(slog.String("service", "market-data"))

	cfg := app.Config{
		Name:    "market-data",
		OpsAddr: app.Env("OPS_ADDR", ":8081"),
	}
	if err := app.Run(ctx, cfg, logger); err != nil {
		return fmt.Errorf("market-data: %w", err)
	}
	return nil
}
