package middleware

import (
	"math/rand"
	"net/http"
	"time"

	"golang.org/x/time/rate"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/internal/middleware/configs"
)

type RatelimitTransport struct {
	next        http.RoundTripper
	limiter     *rate.Limiter
	sem         chan struct{}
	startJitter time.Duration
}

func NewRatelimitTransport(next http.RoundTripper, cfg configs.Ratelimit) *RatelimitTransport {
	return &RatelimitTransport{
		next:        next,
		limiter:     rate.NewLimiter(rate.Limit(cfg.RPS), cfg.Burst),
		sem:         make(chan struct{}, cfg.MaxParallel),
		startJitter: cfg.StartJitter,
	}
}

func (t *RatelimitTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()

	select {
	case t.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	defer func() { <-t.sem }()

	if err := t.limiter.Wait(ctx); err != nil {
		return nil, err
	}

	if t.startJitter > 0 {
		delay := time.Duration(rand.Int63n(int64(t.startJitter) + 1))
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, ctx.Err()
		case <-timer.C:
		}
	}

	return t.next.RoundTrip(req)
}
