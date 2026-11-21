package queue

import (
	"context"
	"fmt"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/searchqueue"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
	"github.com/nats-io/nats.go/jetstream"
)

type PublisherConfig struct {
	Subject string
}

type Publisher struct {
	js  jetstream.JetStream
	cfg PublisherConfig
}

func NewPublisher(js jetstream.JetStream, cfg PublisherConfig) *Publisher {
	return &Publisher{js: js, cfg: cfg}
}

func (p *Publisher) Publish(ctx context.Context, result models.Result) error {
	data, err := searchqueue.EncodeResult(resultToMsg(result))
	if err != nil {
		return fmt.Errorf("encode result: %w", err)
	}

	if _, err := p.js.Publish(ctx, p.cfg.Subject, data); err != nil {
		return fmt.Errorf("publish result: %w", err)
	}
	return nil
}
