// Command notion-bridge calls Claude Code from Notion comments.
//
// It receives Notion's comment.created webhooks and, when a comment contains
// the trigger word, starts a Claude Code routine run that answers in the same
// discussion. See the README next to this module for the setup.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/IlyaBarashkov/fx-trading-platform/tools/notion-bridge/internal/app"
	"github.com/IlyaBarashkov/fx-trading-platform/tools/notion-bridge/internal/bridge"
	"github.com/IlyaBarashkov/fx-trading-platform/tools/notion-bridge/internal/notion"
	"github.com/IlyaBarashkov/fx-trading-platform/tools/notion-bridge/internal/routine"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

type config struct {
	addr          string
	webhookSecret string
	notionToken   string
	fireURL       string
	routineToken  string
	trigger       string
}

func loadConfig() (config, error) {
	cfg := config{
		// PORT is what most container hosts (Cloud Run, Render, Koyeb) set.
		addr:          app.Env("ADDR", ":"+app.Env("PORT", "8080")),
		webhookSecret: os.Getenv("NOTION_WEBHOOK_SECRET"),
		notionToken:   os.Getenv("NOTION_TOKEN"),
		fireURL:       os.Getenv("ROUTINE_FIRE_URL"),
		routineToken:  os.Getenv("ROUTINE_TOKEN"),
		trigger:       app.Env("TRIGGER", "@claude"),
	}
	var errs []error
	for _, v := range []struct{ name, value string }{
		{"NOTION_TOKEN", cfg.notionToken},
		{"ROUTINE_FIRE_URL", cfg.fireURL},
		{"ROUTINE_TOKEN", cfg.routineToken},
	} {
		if v.value == "" {
			errs = append(errs, fmt.Errorf("%s is required", v.name))
		}
	}
	return cfg, errors.Join(errs...)
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With(slog.String("service", "notion-bridge"))

	cfg, err := loadConfig()
	if err != nil {
		return fmt.Errorf("notion-bridge config: %w", err)
	}
	if cfg.webhookSecret == "" {
		logger.WarnContext(ctx, "NOTION_WEBHOOK_SECRET is empty: setup mode, only the verification request is accepted")
	}

	httpClient := &http.Client{Timeout: 15 * time.Second}
	h := bridge.New(
		bridge.Config{Secret: cfg.webhookSecret, Trigger: cfg.trigger},
		notion.NewClient(httpClient, notion.DefaultBaseURL, cfg.notionToken),
		routine.NewClient(httpClient, cfg.fireURL, cfg.routineToken),
		logger,
	)

	appCfg := app.Config{
		Name:    "notion-bridge",
		OpsAddr: cfg.addr,
		Routes: func(mux *http.ServeMux) {
			mux.Handle("POST /webhooks/notion", h)
		},
	}
	if err := app.Run(ctx, appCfg, logger); err != nil {
		return fmt.Errorf("notion-bridge: %w", err)
	}
	return nil
}
