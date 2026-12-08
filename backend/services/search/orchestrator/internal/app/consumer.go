package app

import (
	"context"
	"fmt"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/config"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/consumer"
	natsconsumer "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/consumer/nats"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/closer"
)

func (a *App) initConsumer(ctx context.Context, cfg config.Config, js jetstream.JetStream, uc workflow.SaveResultUseCase) (*consumer.Consumer, error) {
	source, err := natsconsumer.NewConsumer(ctx, js, cfg.NATS.Consumer, a.log)
	if err != nil {
		return nil, err
	}
	a.cleanup.Add(closer.NoError(source.Close))

	saver := workflow.NewSaveResult(uc, cfg.Workflow.SaveResult, a.log)

	return consumer.New(source, saver, a.log), nil
}

func (a *App) startConsumer(ctx context.Context, cons *consumer.Consumer) error {
	if err := cons.Run(ctx); err != nil {
		return fmt.Errorf("run result consumer: %w", err)
	}

	return nil
}
