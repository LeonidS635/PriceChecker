package app

import (
	"context"
	"fmt"
	"time"

	natsclient "github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/config"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage/redis"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/usecase"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/closer"
)

func (a *App) newUseCase(ctx context.Context, cfg config.Config) (*usecase.UseCase, error) {
	repository, err := redis.New(ctx, cfg.Redis)
	if err != nil {
		return nil, fmt.Errorf("init redis: %w", err)
	}
	a.cleanup.Add(closer.NoError(repository.Close))

	store := storage.New(repository, cfg.Storage)

	return usecase.New(store, cfg.UseCase), nil
}

func (a *App) connectNATS(ctx context.Context, cfg config.Config) (jetstream.JetStream, error) {
	timeout := natsclient.DefaultTimeout
	if deadline, ok := ctx.Deadline(); ok {
		timeout = time.Until(deadline)
	}

	nc, err := natsclient.Connect(cfg.NATS.URL, natsclient.Timeout(timeout))
	if err != nil {
		return nil, fmt.Errorf("connect: %w", err)
	}
	a.cleanup.Add(closer.NoError(nc.Close))

	js, err := jetstream.New(nc)
	if err != nil {
		return nil, fmt.Errorf("create jetstream client: %w", err)
	}

	return js, nil
}
