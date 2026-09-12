package middleware

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/sony/gobreaker/v2"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/internal/middleware/configs"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/reserr"
)

// errBreakerTrip is a mock error used to signal the circuit breaker trip.
var errBreakerTrip = errors.New("circuit breaker: trip")

type BreakerTransport struct {
	next http.RoundTripper
	cb   *gobreaker.CircuitBreaker[*http.Response]
	cfg  configs.Breaker
}

func NewBreakerTransport(next http.RoundTripper, cfg configs.Breaker) *BreakerTransport {
	settings := gobreaker.Settings{
		Name:        cfg.Name,
		MaxRequests: cfg.HalfOpenMax,
		Timeout:     cfg.Cooldown,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= cfg.Threshold
		},
		OnStateChange: func(name string, from, to gobreaker.State) {
			fmt.Printf("circuit breaker '%s' state changed from %s to %s\n", name, from, to)
		},
	}
	return &BreakerTransport{
		next: next,
		cb:   gobreaker.NewCircuitBreaker[*http.Response](settings),
		cfg:  cfg,
	}
}

func (t *BreakerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	var (
		origResp *http.Response
		origErr  error
	)
	_, breakerErr := t.cb.Execute(func() (*http.Response, error) {
		resp, err := t.next.RoundTrip(req)
		origResp, origErr = resp, err

		if t.cfg.ShouldTrip(resp, err) {
			return nil, errBreakerTrip
		}
		return nil, nil
	})

	if errors.Is(breakerErr, gobreaker.ErrOpenState) || errors.Is(breakerErr, gobreaker.ErrTooManyRequests) {
		return nil, reserr.ErrCircuitBreakerOpen
	}
	return origResp, origErr
}
