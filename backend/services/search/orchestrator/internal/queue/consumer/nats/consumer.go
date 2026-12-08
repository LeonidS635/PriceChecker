package nats

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/nats-io/nats.go/jetstream"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/consumer"
)

type Config struct {
	Stream        string
	Subject       string
	Durable       string
	AckWait       time.Duration
	MaxDeliver    int
	MaxAckPending int
}

type Consumer struct {
	iter jetstream.MessagesContext
	log  *slog.Logger
}

var _ consumer.ResultSource = (*Consumer)(nil)

func NewConsumer(ctx context.Context, js jetstream.JetStream, cfg Config, log *slog.Logger) (*Consumer, error) {
	brokerConsumer, err := js.CreateOrUpdateConsumer(ctx, cfg.Stream, jetstream.ConsumerConfig{
		Durable:       cfg.Durable,
		FilterSubject: cfg.Subject,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       cfg.AckWait,
		MaxDeliver:    cfg.MaxDeliver,
		MaxAckPending: cfg.MaxAckPending,
	})
	if err != nil {
		return nil, fmt.Errorf("create consumer: %w", err)
	}

	iter, err := brokerConsumer.Messages(jetstream.PullMaxMessages(1))
	if err != nil {
		return nil, fmt.Errorf("create message iterator: %w", err)
	}

	return &Consumer{iter: iter, log: log}, nil
}

func (c *Consumer) Close() {
	c.iter.Stop()
}

func (c *Consumer) Run(ctx context.Context, handler consumer.Handler) error {
	for {
		msg, err := c.iter.Next(jetstream.NextContext(ctx))
		if err != nil {
			return fmt.Errorf("read message: %w", err)
		}

		if err := c.process(ctx, msg, handler); err != nil {
			c.log.Error("process message", "error", err)
		}
	}
}

func (c *Consumer) process(ctx context.Context, msg jetstream.Msg, handler consumer.Handler) error {
	handled, err := handler.Handle(ctx, msg.Data())
	if err != nil {
		// Leave the message unacknowledged; JetStream schedules redelivery.
		return fmt.Errorf("handle message: %w", err)
	}

	if !handled {
		if err := msg.Term(); err != nil {
			return fmt.Errorf("terminate message: %w", err)
		}
		return nil
	}

	if err := msg.Ack(); err != nil {
		return fmt.Errorf("ack message: %w", err)
	}

	return nil
}
