package parsersregistry

import (
	"context"
	"net/http"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/parsers-registry/parsers/aerobay"
)

type parser interface {
	Login(ctx context.Context, username, password string) ([]*http.Cookie, error)
	Logout(ctx context.Context, cookies []*http.Cookie) error
}

type Registry struct {
	parsers map[sites.ID]parser
}

func NewRegistry() *Registry {
	return &Registry{
		parsers: map[sites.ID]parser{
			sites.Aerobay: aerobay.New(),
		},
	}
}

func (r *Registry) Login(ctx context.Context, id sites.ID, username, password string) ([]*http.Cookie, error) {
	p, ok := r.parsers[id]
	if !ok {
		return nil, &apperror.Error{
			Kind:      apperror.ErrUnsupportedSite,
			SiteID:    id,
			Operation: apperror.OperationLogin,
		}
	}
	cookies, err := p.Login(ctx, username, password)
	if err != nil {
		return nil, normalizeError(id, apperror.OperationLogin, err)
	}
	return cookies, nil
}

func (r *Registry) Logout(ctx context.Context, id sites.ID, cookies []*http.Cookie) error {
	p, ok := r.parsers[id]
	if !ok {
		return &apperror.Error{
			Kind:      apperror.ErrUnsupportedSite,
			SiteID:    id,
			Operation: apperror.OperationLogout,
		}
	}
	if err := p.Logout(ctx, cookies); err != nil {
		return normalizeError(id, apperror.OperationLogout, err)
	}
	return nil
}
