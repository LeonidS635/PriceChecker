package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/config"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/infra/queue"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/infra/sessionmanager"
	parsersregistry "github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/parsers-registry"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/pipeline"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/usecase"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

type Config struct {
	ShutdownTimeout time.Duration
}

type App struct {
	pipeline *pipeline.Pipeline
	natsConn *nats.Conn
	grpcConn *grpc.ClientConn
	log      *slog.Logger
	cfg      Config
}

func New(cfg config.Config) (_ *App, err error) {
	log := slog.Default()
	a := &App{
		log: log,
		cfg: Config{
			ShutdownTimeout: cfg.Runtime.ShutdownTimeout,
		},
	}
	defer func() {
		if err != nil {
			a.close()
		}
	}()

	a.natsConn, err = nats.Connect(cfg.NATS.URL)
	if err != nil {
		return nil, fmt.Errorf("nats connect: %w", err)
	}

	js, err := jetstream.New(a.natsConn)
	if err != nil {
		return nil, fmt.Errorf("nats jetstream: %w", err)
	}

	consumer := queue.NewConsumer(js, queue.ConsumerConfig{
		StreamName:    cfg.NATS.Consumer.Stream,
		Durable:       cfg.NATS.Consumer.Durable,
		FilterSubject: cfg.NATS.Consumer.Subject,
		AckWait:       cfg.NATS.Consumer.AckWait,
		MaxDeliver:    cfg.NATS.Consumer.MaxDeliver,
	}, log)

	publisher := queue.NewPublisher(js, queue.PublisherConfig{
		Subject: cfg.NATS.Publisher.Subject,
	})

	a.grpcConn, err = grpc.NewClient(
		cfg.SessionManager.Addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return nil, fmt.Errorf("dial session-manager: %w", err)
	}

	registry := parsersregistry.NewRegistry()
	parser, err := registry.Parser(cfg.Search.SiteID)
	if err != nil {
		return nil, err
	}

	uc := usecase.NewSearchUseCase(
		sessionmanager.NewClient(a.grpcConn),
		parser,
		usecase.Config{
			SiteID:      cfg.Search.SiteID,
			MaxAttempts: cfg.Search.MaxAttempts,
			Timeout:     cfg.Search.TaskTimeout,
		},
	)

	a.pipeline = pipeline.New(consumer, publisher, uc, log)

	return a, nil
}

func (a *App) Run(ctx context.Context) error {
	return a.pipeline.Run(ctx)
}

// Close drains NATS (with timeout) and closes connections. Call after Run returns.
func (a *App) Close() {
	a.log.Info("shutting down searcher")

	ctx, cancel := context.WithTimeout(context.Background(), a.cfg.ShutdownTimeout)
	defer cancel()

	done := make(chan struct{})
	go func() {
		defer close(done)
		if a.natsConn != nil {
			if err := a.natsConn.Drain(); err != nil {
				a.log.Error("nats drain", "err", err)
			}
		}
	}()

	select {
	case <-done:
	case <-ctx.Done():
		a.log.Warn("searcher shutdown timed out")
	}

	a.close()
}

func (a *App) close() {
	if a.natsConn != nil {
		a.natsConn.Close()
		a.natsConn = nil
	}
	if a.grpcConn != nil {
		_ = a.grpcConn.Close()
		a.grpcConn = nil
	}
}
