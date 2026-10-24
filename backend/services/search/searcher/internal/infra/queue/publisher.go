package queue

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
	"github.com/nats-io/nats.go/jetstream"
)

type PublisherConfig struct {
	Subject string
}

// Publisher publishes search results to a NATS subject.
type Publisher struct {
	js  jetstream.JetStream
	cfg PublisherConfig
}

func NewPublisher(js jetstream.JetStream, cfg PublisherConfig) *Publisher {
	return &Publisher{js: js, cfg: cfg}
}

func (p *Publisher) Publish(ctx context.Context, result models.Result) error {
	data, err := json.Marshal(fromDomain(result))
	if err != nil {
		return fmt.Errorf("marshal result: %w", err)
	}

	if _, err := p.js.Publish(ctx, p.cfg.Subject, data); err != nil {
		return fmt.Errorf("publish result: %w", err)
	}
	return nil
}
