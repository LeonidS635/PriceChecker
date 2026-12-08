package storage

import (
	"context"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/usecase"
)

type ResultEntry struct {
	Cursor  string
	Payload []byte
}

type Repository interface {
	// CreateSearch stores search metadata and initializes result storage.
	CreateSearch(ctx context.Context, searchID string, fields map[string]string, expiresAt time.Time) error

	// GetSearch retrieves the metadata of a search.
	GetSearch(ctx context.Context, searchID string) (map[string]string, error)

	// AppendResult adds a task result to the search's result stream.
	// Only the first result per deduplication key is kept; missing searches are ignored without error.
	AppendResult(ctx context.Context, searchID, deduplicationKey string, payload []byte) error

	// ReadResults retrieves a batch of search results after the cursor.
	// An empty cursor starts reading from the beginning.
	ReadResults(ctx context.Context, searchID string, afterCursor string) ([]ResultEntry, error)
}

type Config struct {
	// OperationTimeout bounds CreateSearch, GetSearch and AppendResult.
	// Blocking ReadResults uses only its caller's context.
	OperationTimeout time.Duration
}

type Store struct {
	repository Repository
	cfg        Config
}

var _ usecase.Storage = (*Store)(nil)

func New(repository Repository, cfg Config) *Store {
	return &Store{
		repository: repository,
		cfg:        cfg,
	}
}
