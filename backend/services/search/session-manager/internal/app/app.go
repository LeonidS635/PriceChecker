package app

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"os"

	smpb "github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/pkg/pb/session-manager"
	"google.golang.org/grpc"
)

const defaultGRPCAddr = ":50051"

type App struct {
	addr       string
	grpcServer *grpc.Server
}

func New(ctx context.Context) (*App, error) {
	srv, err := NewServer(ctx)
	if err != nil {
		return nil, err
	}

	addr := os.Getenv("SESSION_MANAGER_GRPC_ADDR")
	if addr == "" {
		addr = defaultGRPCAddr
	}

	grpcServer := grpc.NewServer()
	smpb.RegisterSessionManagerServer(grpcServer, srv)

	return &App{
		addr:       addr,
		grpcServer: grpcServer,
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
	a.grpcServer.GracefulStop()
}
