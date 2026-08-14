package app

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/config"
	smpb "github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/pkg/pb/session-manager"
	"google.golang.org/grpc"
)

type App struct {
	addr            string
	shutdownTimeout time.Duration
	grpcServer      *grpc.Server
}

func New(ctx context.Context, cfg config.Config) (*App, error) {
	srv, err := NewServer(ctx, cfg)
	if err != nil {
		return nil, err
	}

	grpcServer := grpc.NewServer()
	smpb.RegisterSessionManagerServer(grpcServer, srv)

	return &App{
		addr:            cfg.Server.GRPCAddr,
		shutdownTimeout: cfg.Server.ShutdownTimeout,
		grpcServer:      grpcServer,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	lis, err := net.Listen("tcp", a.addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", a.addr, err)
	}

	slog.Info("session-manager listening", "addr", a.addr)
	if err := a.grpcServer.Serve(lis); err != nil {
		return fmt.Errorf("serve: %w", err)
	}

	return nil
}

func (a *App) Stop(ctx context.Context) {
	slog.Info("shutting down grpc server")

	done := make(chan struct{})
	go func() {
		a.grpcServer.GracefulStop()
		close(done)
	}()

	timer := time.NewTimer(a.shutdownTimeout)
	defer timer.Stop()

	select {
	case <-done:
	case <-timer.C:
		a.grpcServer.Stop()
	}
}
