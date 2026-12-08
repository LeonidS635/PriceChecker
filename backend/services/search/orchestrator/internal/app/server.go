package app

import (
	"context"
	"errors"
	"fmt"
	"net"

	"github.com/nats-io/nats.go/jetstream"
	"google.golang.org/grpc"

	grpcadapter "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/api/grpc"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/config"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/publisher"
	natspublisher "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/publisher/nats"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/closer"
)

type serverUseCase interface {
	workflow.StartSearchUseCase
	workflow.GetSearchUseCase
	workflow.WatchSearchUseCase
}

type server struct {
	listener net.Listener
	grpc     *grpc.Server
	handler  *grpcadapter.Handler
}

func (s server) gracefulStop() {
	s.handler.StopWatches()
	s.grpc.GracefulStop()
}

func (s server) stop() {
	s.grpc.Stop()
}

func (a *App) initServer(ctx context.Context, cfg config.Config, js jetstream.JetStream, uc serverUseCase) (*server, error) {
	var listenConfig net.ListenConfig

	listener, err := listenConfig.Listen(ctx, "tcp", cfg.GRPC.Address)
	if err != nil {
		return nil, fmt.Errorf("listen: %w", err)
	}
	a.cleanup.Add(func() error {
		// Serve closes its listener; cleanup also covers failures before Serve.
		if err := listener.Close(); err != nil && !errors.Is(err, net.ErrClosed) {
			return fmt.Errorf("close grpc listener: %w", err)
		}

		return nil
	})

	a.log.Info("gRPC server initialized", "address", listener.Addr().String())

	messagePublisher := natspublisher.NewPublisher(js, cfg.NATS.Publisher)
	taskPublisher := publisher.New(messagePublisher)

	startSearch := workflow.NewStartSearch(uc, taskPublisher, cfg.Workflow.StartSearch, a.log)
	getSearch := workflow.NewGetSearch(uc)
	watchSearch := workflow.NewWatchSearch(uc)

	handler := grpcadapter.New(startSearch, getSearch, watchSearch, cfg.GRPC.Handler, a.log)
	a.cleanup.Add(closer.NoError(handler.StopWatches))

	grpcServer := grpc.NewServer()
	a.cleanup.Add(closer.NoError(grpcServer.Stop))

	pb.RegisterOrchestratorServer(grpcServer, handler)

	return &server{listener: listener, grpc: grpcServer, handler: handler}, nil
}

func (a *App) startServer(srv *server) error {
	if err := srv.grpc.Serve(srv.listener); err != nil && !errors.Is(err, grpc.ErrServerStopped) {
		return fmt.Errorf("serve grpc: %w", err)
	}

	return nil
}
