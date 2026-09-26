package resilience

import (
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/internal/middleware/configs"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/policy"
)

const (
	priorityRatelimit = 1
	priorityBreaker   = 2
	priorityRetry     = 3
)

type config interface {
	Validate() error
}

type profileLayer struct {
	priority int
	cfg      config
}

// Profile describes which resilience layers to apply to an HTTP transport.
type Profile struct {
	name   string
	layers []profileLayer
}

func (p *Profile) setLayer(l profileLayer) {
	for i := range p.layers {
		if p.layers[i].priority == l.priority {
			p.layers[i] = l
			return
		}
	}
	p.layers = append(p.layers, l)
}

type option func(*Profile)

// NewProfile builds a Profile from options.
func NewProfile(name string, opts ...option) Profile {
	p := Profile{name: name}
	for _, opt := range opts {
		opt(&p)
	}
	return p
}

// WithRetry enables retries.
func WithRetry(p policy.Retry) option {
	return func(prof *Profile) {
		prof.setLayer(profileLayer{
			priority: priorityRetry,
			cfg:      configs.RetryFromPolicy(p),
		})
	}
}

// WithRateLimit enables rate limiting.
func WithRateLimit(p policy.Ratelimit) option {
	return func(prof *Profile) {
		prof.setLayer(profileLayer{
			priority: priorityRatelimit,
			cfg:      configs.RatelimitFromPolicy(p),
		})
	}
}

// WithBreaker enables the circuit breaker.
func WithBreaker(p policy.Breaker) option {
	return func(prof *Profile) {
		prof.setLayer(profileLayer{
			priority: priorityBreaker,
			cfg:      configs.BreakerFromPolicy(prof.name, p),
		})
	}
}
