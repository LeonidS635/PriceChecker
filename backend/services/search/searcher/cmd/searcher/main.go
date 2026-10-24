package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/app"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/config"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	err := run(ctx)

	if ctx.Err() != nil {
		// context cancelled by signal
	} else if err != nil {
		slog.Error("searcher stopped", "err", err)
		os.Exit(1)
	}

	slog.Info("searcher gracefully stopped")
}

func run(ctx context.Context) error {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	a, err := app.New(cfg)
	if err != nil {
		return fmt.Errorf("init app: %w", err)
	}
	defer a.Close()

	return a.Run(ctx)
}
