package parsersregistry

import (
	"context"
	"fmt"
	"net/http"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/parsers-registry/parsers/aerobay"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/usecase"
)

type httpParser interface {
	Search(ctx context.Context, cookies []*http.Cookie, partNumber string) ([]models.Offer, error)
}

type Registry struct {
	parsers map[sites.ID]httpParser
}

func NewRegistry() *Registry {
	return &Registry{
		parsers: map[sites.ID]httpParser{
			sites.Aerobay: aerobay.New(),
		},
	}
}

func (r *Registry) Parser(siteID sites.ID) (usecase.Parser, error) {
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
	parser httpParser
}

func (p siteParser) Search(ctx context.Context, cookies models.Cookies, partNumber string) ([]models.Offer, error) {
	offers, err := p.parser.Search(ctx, toHTTPCookies(cookies), partNumber)
	if err != nil {
		return nil, normalizeError(p.siteID, err)
	}
	return offers, nil
}

func toHTTPCookies(cookies models.Cookies) []*http.Cookie {
	result := make([]*http.Cookie, len(cookies))
	for i, c := range cookies {
		result[i] = &http.Cookie{
			Name:   c.Name,
			Value:  c.Value,
			Path:   c.Path,
			Domain: c.Domain,
			Secure: c.Secure,
		}
	}

	return result
}
