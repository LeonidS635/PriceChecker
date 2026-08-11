package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/app"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))

	// TODO: load config

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	a, err := app.New(ctx)
	if err != nil {
		slog.Error("failed to init app", "err", err)
		os.Exit(1)
	}

	go func() {
		if err := a.Run(ctx); err != nil {
			slog.Error("app stopped with error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	a.Stop(ctx)

	slog.Info("session-manager gracefully stopped")
}
