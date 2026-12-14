// Command gateway runs the gateway service.
//
// Exposes the platform to clients over REST (grpc-gateway) and gRPC.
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

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With(slog.String("service", "gateway"))

	cfg := app.Config{
		Name:    "gateway",
		OpsAddr: app.Env("OPS_ADDR", ":8080"),
	}
	if err := app.Run(ctx, cfg, logger); err != nil {
		return fmt.Errorf("gateway: %w", err)
	}
	return nil
}
