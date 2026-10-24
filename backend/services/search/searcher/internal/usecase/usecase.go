package usecase

import (
	"context"
	"net/http"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
	"github.com/google/uuid"
)

type (
	SessionProvider interface {
		Ensure(ctx context.Context, userID uuid.UUID, siteID sites.ID, invalidGeneration int64) (*models.Session, error)
	}

	Parser interface {
		Search(ctx context.Context, cookies []*http.Cookie, partNumber string) ([]models.Offer, error)
	}
)

type Config struct {
	SiteID      sites.ID
	MaxAttempts int
	Timeout     time.Duration
}

type SearchUseCase struct {
	sessions SessionProvider
	parser   Parser
	cfg      Config
}

func NewSearchUseCase(sessions SessionProvider, parser Parser, cfg Config) *SearchUseCase {
	return &SearchUseCase{
		sessions: sessions,
		parser:   parser,
		cfg:      cfg,
	}
}
