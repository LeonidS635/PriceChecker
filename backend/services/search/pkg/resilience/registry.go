package resilience

import (
	"fmt"
	"net/http"
	"sort"
	"sync"
)

type profileRegistry struct {
	mu sync.Mutex
	m  map[string]Profile
}

var defaultRegistry = &profileRegistry{
	m: map[string]Profile{
		LoginProfileName:  LoginProfile,
		SearchProfileName: SearchProfile,
	},
}

// Register stores a profile under name. Returns false if the name is already taken.
func Register(name string, p Profile) (bool, error) {
	for _, l := range p.layers {
		if err := l.policy.validate(); err != nil {
			return false, fmt.Errorf("resilience: invalid policy: %w", err)
		}
	}
	return defaultRegistry.register(name, p), nil
}

func (r *profileRegistry) register(name string, p Profile) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.m[name]; exists {
		return false
	}
	r.m[name] = p
	return true
}

func (r *profileRegistry) get(name string) (Profile, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.m[name]
	if !ok {
		return Profile{}, false
	}
	return p, true
}

// NewTransport looks up a registered profile and builds a fresh RoundTripper chain
// ordered by option priority (retry → rate limit → breaker).
// Each call creates its own limiter and breaker.
func NewTransport(name string, base http.RoundTripper) (http.RoundTripper, error) {
	p, ok := defaultRegistry.get(name)
	if !ok {
		return nil, fmt.Errorf("resilience: profile %q not registered", name)
	}
	if base == nil {
		return nil, fmt.Errorf("resilience: base transport is required")
	}

	layers := append([]profileLayer(nil), p.layers...)
	sort.Slice(layers, func(i, j int) bool {
		return layers[i].priority < layers[j].priority
	})

	rt := base
	for _, l := range layers {
		switch pol := l.policy.(type) {
		case RetryPolicy:
			rt = newRetryTransport(rt, pol)
		case RateLimitPolicy:
			rt = newRateLimitTransport(rt, pol)
		case BreakerPolicy:
			rt = newBreakerTransport(name, rt, pol)
		}
	}
	return rt, nil
}
