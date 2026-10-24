package parsersregistry

import (
	"context"
	"fmt"
	"net/http"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/parsers-registry/parsers/aerobay"
)

type Parser interface {
	Search(ctx context.Context, cookies []*http.Cookie, partNumber string) ([]models.Offer, error)
}

type Registry struct {
	parsers map[sites.ID]Parser
}

func NewRegistry() *Registry {
	return &Registry{
		parsers: map[sites.ID]Parser{
			sites.Aerobay: aerobay.New(),
		},
	}
}

func (r *Registry) Parser(siteID sites.ID) (Parser, error) {
	p, ok := r.parsers[siteID]
	if !ok {
		return nil, &apperror.Error{
			Kind:      apperror.ErrUnsupportedSite,
			SiteID:    siteID,
			Operation: apperror.OperationSearch,
			Cause:     fmt.Errorf("no parser registered for site_id %d", siteID),
		}
	}

	return siteParser{siteID: siteID, parser: p}, nil
}

type siteParser struct {
	siteID sites.ID
	parser Parser
}

func (p siteParser) Search(ctx context.Context, cookies []*http.Cookie, partNumber string) ([]models.Offer, error) {
	offers, err := p.parser.Search(ctx, cookies, partNumber)
	if err != nil {
		return nil, normalizeError(p.siteID, err)
	}
	return offers, nil
}
