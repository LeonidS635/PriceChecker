package resilience

import (
	"fmt"
	"net/http"
	"sort"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/internal/middleware"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/internal/middleware/configs"
)

// NewTransport builds an http.RoundTripper chain from the given profile.
func NewTransport(p Profile, base http.RoundTripper) (http.RoundTripper, error) {
	if base == nil {
		return nil, fmt.Errorf("resilience: base transport is required")
	}

	for _, l := range p.layers {
		if err := l.cfg.Validate(); err != nil {
			return nil, fmt.Errorf("resilience: invalid config: %w", err)
		}
	}

	layers := append([]profileLayer(nil), p.layers...)
	sort.Slice(layers, func(i, j int) bool {
		return layers[i].priority < layers[j].priority
	})

	rt := base
	for _, l := range layers {
		switch cfg := l.cfg.(type) {
		case configs.Retry:
			rt = middleware.NewRetryTransport(rt, cfg)
		case configs.Ratelimit:
			rt = middleware.NewRatelimitTransport(rt, cfg)
		case configs.Breaker:
			rt = middleware.NewBreakerTransport(rt, cfg)
		default:
			return nil, fmt.Errorf("resilience: unknown config type %T", cfg)
		}
	}
	return rt, nil
}

// MustNewTransport is like NewTransport but panics on error.
func MustNewTransport(p Profile, base http.RoundTripper) http.RoundTripper {
	rt, err := NewTransport(p, base)
	if err != nil {
		panic(err)
	}
	return rt
}
