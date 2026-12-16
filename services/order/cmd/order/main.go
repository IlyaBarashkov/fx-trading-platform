// Command order runs the order service.
//
// Accepts, validates and executes orders against current quotes.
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

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With(slog.String("service", "order"))

	cfg := app.Config{
		Name:    "order",
		OpsAddr: app.Env("OPS_ADDR", ":8082"),
	}
	if err := app.Run(ctx, cfg, logger); err != nil {
		return fmt.Errorf("order: %w", err)
	}
	return nil
}
