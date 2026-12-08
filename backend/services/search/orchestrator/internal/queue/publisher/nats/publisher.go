package nats

import (
	"context"
	"fmt"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/publisher"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

type Config struct {
	Subjects       map[sites.ID]string
	PublishTimeout time.Duration
}

type Publisher struct {
	js  jetstream.JetStream
	cfg Config
}

var _ publisher.MessagePublisher = (*Publisher)(nil)

func NewPublisher(js jetstream.JetStream, cfg Config) *Publisher {
	return &Publisher{js: js, cfg: cfg}
}

func (p *Publisher) Publish(ctx context.Context, siteID sites.ID, deduplicationKey string, msg []byte) error {
	ctx, cancel := context.WithTimeout(ctx, p.cfg.PublishTimeout)
	defer cancel()

	// NATS suppresses repeated publications with the same key.
	_, err := p.js.Publish(ctx, p.cfg.Subjects[siteID], msg, jetstream.WithMsgID(deduplicationKey))
	if err != nil {
		return fmt.Errorf("publish task: %w", err)
	}

	return nil
}
