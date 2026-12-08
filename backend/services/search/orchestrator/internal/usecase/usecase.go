package usecase

import (
	"context"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/google/uuid"
)

type Config struct {
	MaxParts         int
	MaxPartNumberLen int
	EnabledSites     []sites.ID
	SearchLifetime   time.Duration
}

type Storage interface {
	// CreateSearch stores a search and initializes result storage.
	CreateSearch(ctx context.Context, search domain.Search) error

	// GetSearch retrieves a search by its ID.
	GetSearch(ctx context.Context, searchID uuid.UUID) (domain.Search, error)

	// AppendResult adds a task result to the search's result stream.
	// Only the first result per task is kept; missing searches are ignored without error.
	AppendResult(ctx context.Context, result domain.Result) error

	// ReadResults retrieves a batch of search results after the given position.
	// A nil position starts reading from the beginning.
	ReadResults(ctx context.Context, searchID uuid.UUID, after *domain.ResultPosition) ([]domain.ResultRecord, error)
}

type UseCase struct {
	store Storage
	cfg   Config
}

func New(store Storage, cfg Config) *UseCase {
	return &UseCase{
		store: store,
		cfg:   cfg,
	}
}
