package parsersregistry

import (
	"context"
	"fmt"
	"net/http"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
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
			sites.Aerobay: &aerobay.AeroBay{},
		},
	}
}

func (r *Registry) Login(ctx context.Context, id sites.ID, username, password string) ([]*http.Cookie, error) {
	p, ok := r.parsers[id]
	if !ok {
		return nil, Error{
			ParserName: id.String(),
			Operation:  "login",
			Err:        fmt.Errorf("parser not found"),
		}
	}
	cookies, err := p.Login(ctx, username, password)
	if err != nil {
		return nil, Error{
			ParserName: id.String(),
			Operation:  "login",
			Err:        err,
		}
	}
	return cookies, nil
}

func (r *Registry) Logout(ctx context.Context, id sites.ID, cookies []*http.Cookie) error {
	p, ok := r.parsers[id]
	if !ok {
		return Error{
			ParserName: id.String(),
			Operation:  "logout",
			Err:        fmt.Errorf("parser not found"),
		}
	}
	if err := p.Logout(ctx, cookies); err != nil {
		return Error{
			ParserName: id.String(),
			Operation:  "logout",
			Err:        err,
		}
	}
	return nil
}
