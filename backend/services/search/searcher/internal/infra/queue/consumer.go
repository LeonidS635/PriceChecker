package queue

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/pipeline"
	"github.com/nats-io/nats.go/jetstream"
)

type ConsumerConfig struct {
	StreamName    string
	Durable       string
	FilterSubject string
	AckWait       time.Duration // must cover worst-case task processing time
	MaxDeliver    int
}

// Consumer is a JetStream pull consumer of task messages.
type Consumer struct {
	js   jetstream.JetStream
	iter jetstream.MessagesContext
	cfg  ConsumerConfig
	log  *slog.Logger
}

func NewConsumer(js jetstream.JetStream, cfg ConsumerConfig, log *slog.Logger) *Consumer {
	return &Consumer{js: js, cfg: cfg, log: log}
}

// Start creates the durable consumer and message iterator.
func (c *Consumer) Start(ctx context.Context) error {
	cons, err := c.js.CreateOrUpdateConsumer(ctx, c.cfg.StreamName, jetstream.ConsumerConfig{
		Durable:       c.cfg.Durable,
		FilterSubject: c.cfg.FilterSubject,
		AckPolicy:     jetstream.AckExplicitPolicy,
		AckWait:       c.cfg.AckWait,
		MaxDeliver:    c.cfg.MaxDeliver,
		MaxAckPending: 1, // one in-flight task per site worker
	})
	if err != nil {
		return fmt.Errorf("create consumer: %w", err)
	}

	iter, err := cons.Messages()
	if err != nil {
		return fmt.Errorf("open messages iterator: %w", err)
	}
	c.iter = iter

	// Next() blocks and does not take ctx — stop the iterator on cancel.
	go func() {
		<-ctx.Done()
		iter.Stop()
	}()

	c.log.Info("searcher consumer started",
		"stream", c.cfg.StreamName,
		"filter_subject", c.cfg.FilterSubject,
		"durable", c.cfg.Durable,
	)

	return nil
}

// Next blocks until the next valid task message, context cancel, or consumer close.
func (c *Consumer) Next(ctx context.Context) (pipeline.Message, error) {
	if c.iter == nil {
		return nil, fmt.Errorf("consumer is not started")
	}

	for {
		msg, err := c.iter.Next()
		if err != nil {
			return nil, fmt.Errorf("fetch next message: %w", err)
		}

		task, err := decodeTask(msg.Data())
		if err != nil {
			c.log.Error("invalid task message", "err", err)
			_ = msg.Term()
			continue
		}

		return &message{msg: msg, task: task}, nil
	}
}

type message struct {
	msg  jetstream.Msg
	task models.Task
}

func (m *message) Task() models.Task { return m.task }
func (m *message) Ack() error        { return m.msg.Ack() }
func (m *message) Nak() error        { return m.msg.Nak() }
