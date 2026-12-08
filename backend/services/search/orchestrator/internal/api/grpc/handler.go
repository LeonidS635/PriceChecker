package grpc

import (
	"context"
	"log/slog"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
)

type (
	SearchStarter interface {
		// StartSearch creates a search and publishes its tasks.
		StartSearch(ctx context.Context, in workflow.StartSearchInput) (domain.Search, error)
	}

	SearchGetter interface {
		// GetSearch returns a search owned by the caller.
		GetSearch(ctx context.Context, in workflow.GetSearchInput) (domain.Search, error)
	}

	SearchWatcher interface {
		// WatchSearch streams task results.
		WatchSearch(ctx context.Context, in workflow.WatchSearchInput, stream workflow.SearchStream) error
	}
)

type Config struct {
	MaxWatchSlots    int
	CursorSigningKey []byte
}

type Handler struct {
	pb.UnimplementedOrchestratorServer

	searchStarter SearchStarter
	searchGetter  SearchGetter
	searchWatcher SearchWatcher
	cfg           Config
	log           *slog.Logger
	watchSlots    chan struct{}
	watchesCtx    context.Context
	stopWatches   context.CancelFunc
}

var _ pb.OrchestratorServer = (*Handler)(nil)

func New(searchStarter SearchStarter, searchGetter SearchGetter, searchWatcher SearchWatcher, cfg Config, log *slog.Logger) *Handler {
	watchesCtx, stopWatches := context.WithCancel(context.Background())

	return &Handler{
		searchStarter: searchStarter,
		searchGetter:  searchGetter,
		searchWatcher: searchWatcher,
		cfg:           cfg,
		log:           log,
		watchSlots:    make(chan struct{}, cfg.MaxWatchSlots),
		watchesCtx:    watchesCtx,
		stopWatches:   stopWatches,
	}
}

func getUserIDFromContext(ctx context.Context) (uuid.UUID, error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		return uuid.Nil, status.Error(codes.Unauthenticated, "user-id metadata is required")
	}

	values := md.Get("user-id")
	if len(values) != 1 {
		return uuid.Nil, status.Error(codes.Unauthenticated, "exactly one user-id is required")
	}

	id, err := uuid.Parse(values[0])
	if err != nil || id == uuid.Nil {
		return uuid.Nil, status.Error(codes.Unauthenticated, "invalid user-id")
	}

	return id, nil
}
