package app

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/config"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/consumer"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/closer"
)

type App struct {
	cfg     config.Config
	srv     *server
	cons    *consumer.Consumer
	log     *slog.Logger
	cleanup closer.Closer
}

func New(ctx context.Context, cfg config.Config, log *slog.Logger) (_ *App, err error) {
	ctx, cancel := context.WithTimeout(ctx, cfg.App.InitTimeout)
	defer cancel()

	a := &App{
		cfg:     cfg,
		log:     log,
		cleanup: closer.Closer{},
	}

	defer func() {
		if err == nil {
			return
		}

		cleanupCtx, cancel := context.WithTimeout(context.Background(), a.cfg.App.ShutdownTimeout)
		defer cancel()

		err = errors.Join(err, a.closeResources(cleanupCtx))
	}()

	uc, err := a.newUseCase(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("init usecase: %w", err)
	}

	js, err := a.connectNATS(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("init nats: %w", err)
	}

	a.cons, err = a.initConsumer(ctx, cfg, js, uc)
	if err != nil {
		return nil, fmt.Errorf("init result consumer: %w", err)
	}

	a.srv, err = a.initServer(ctx, cfg, js, uc)
	if err != nil {
		return nil, fmt.Errorf("init grpc server: %w", err)
	}

	return a, nil
}

func (a *App) Run(ctx context.Context) error {
	consumerCtx, cancelConsumer := context.WithCancel(ctx)
	defer cancelConsumer()

	serverDone := make(chan error, 1)
	consumerDone := make(chan error, 1)

	go func() {
		defer close(serverDone)
		serverDone <- a.startServer(a.srv)
	}()
	go func() {
		defer close(consumerDone)
		consumerDone <- a.startConsumer(consumerCtx, a.cons)
	}()

	var runErr error
	select {
	case runErr = <-serverDone:
	case runErr = <-consumerDone:
	case <-ctx.Done():
		runErr = ctx.Err()
	}

	cancelConsumer()

	return errors.Join(runErr, a.shutdown(serverDone, consumerDone))
}

func (a *App) shutdown(serverDone, consumerDone <-chan error) error {
	ctx, cancel := context.WithTimeout(context.Background(), a.cfg.App.ShutdownTimeout)
	defer cancel()

	done := make(chan error, 1)
	go func() {
		a.srv.gracefulStop()

		serverErr := <-serverDone
		consumerErr := <-consumerDone

		cleanupErr := a.closeResources(ctx)
		done <- errors.Join(serverErr, consumerErr, cleanupErr)
	}()

	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		// Even Stop can wait inside gRPC. Do not extend the shutdown budget.
		go a.srv.stop()

		return fmt.Errorf("shutdown orchestrator: %w", ctx.Err())
	}
}

func (a *App) closeResources(ctx context.Context) error {
	done := make(chan error, 1)
	go func() {
		done <- a.cleanup.Close()
	}()

	var err error
	select {
	case err = <-done:
	case <-ctx.Done():
		err = ctx.Err()
	}

	if err != nil {
		return fmt.Errorf("close app resources: %w", err)
	}

	return nil
}
