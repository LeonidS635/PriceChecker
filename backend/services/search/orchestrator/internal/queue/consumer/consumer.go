package consumer

import (
	"context"
	"log/slog"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
)

type (
	ResultSource interface {
		// Run processes messages.
		Run(ctx context.Context, handler Handler) error
	}

	Handler interface {
		// Handle processes an incoming task result message.
		// With no error, true means processed and false means rejected.
		// An error means processing could not be completed.
		Handle(ctx context.Context, msg []byte) (bool, error)
	}

	ResultSaver interface {
		// SaveResult validates and saves a task result.
		SaveResult(ctx context.Context, result domain.Result) error
	}
)

type Consumer struct {
	source ResultSource
	saver  ResultSaver
	log    *slog.Logger
}

var _ Handler = (*Consumer)(nil)

func New(source ResultSource, saver ResultSaver, log *slog.Logger) *Consumer {
	return &Consumer{
		source: source,
		saver:  saver,
		log:    log,
	}
}
