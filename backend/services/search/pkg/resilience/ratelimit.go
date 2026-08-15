package resilience

import (
	"math/rand"
	"net/http"
	"time"

	"golang.org/x/time/rate"
)

type rateLimitTransport struct {
	next        http.RoundTripper
	limiter     *rate.Limiter
	sem         chan struct{}
	startJitter time.Duration
}

func newRateLimitTransport(next http.RoundTripper, p RateLimitPolicy) *rateLimitTransport {
	return &rateLimitTransport{
		next:        next,
		limiter:     rate.NewLimiter(rate.Limit(p.RPS), p.Burst),
		sem:         make(chan struct{}, p.MaxParallel),
		startJitter: p.StartJitter,
	}
}

func (t *rateLimitTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()

	select {
	case t.sem <- struct{}{}:
	case <-ctx.Done():
		return nil, &StatusError{Class: Transient, Err: ctx.Err()}
	}
	defer func() { <-t.sem }()

	if err := t.limiter.Wait(ctx); err != nil {
		return nil, &StatusError{Class: Transient, Err: err}
	}

	if t.startJitter > 0 {
		delay := time.Duration(rand.Int63n(int64(t.startJitter) + 1))
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, &StatusError{Class: Transient, Err: ctx.Err()}
		case <-timer.C:
		}
	}

	return t.next.RoundTrip(req)
}
