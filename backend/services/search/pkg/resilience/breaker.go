package resilience

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/sony/gobreaker/v2"
)

type breakerTransport struct {
	next   http.RoundTripper
	cb     *gobreaker.CircuitBreaker[*http.Response]
	policy BreakerPolicy
}

func newBreakerTransport(name string, next http.RoundTripper, p BreakerPolicy) *breakerTransport {
	settings := gobreaker.Settings{
		Name:        name,
		MaxRequests: p.HalfOpenMax,
		Timeout:     p.Cooldown,
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures >= p.Threshold
		},
		OnStateChange: func(name string, from, to gobreaker.State) {
			fmt.Printf("circuit breaker '%s' state changed from %s to %s\n", name, from, to)
		},
	}
	return &breakerTransport{
		next:   next,
		cb:     gobreaker.NewCircuitBreaker[*http.Response](settings),
		policy: p,
	}
}

func (t *breakerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	resp, err := t.cb.Execute(func() (*http.Response, error) {
		resp, err := t.next.RoundTrip(req)

		class := Classify(resp, err, nil)
		if t.policy.shouldTrip(class) {
			if err != nil {
				return nil, err
			}
			return nil, statusErrorFrom(resp, nil, class)
		}
		// Classes not in TripOn count as success for the breaker
		// (e.g. Auth so bad passwords do not open the circuit).
		return resp, nil
	})

	if err != nil {
		if errors.Is(err, gobreaker.ErrOpenState) || errors.Is(err, gobreaker.ErrTooManyRequests) {
			return nil, &StatusError{
				Class: Blocked,
				Err:   fmt.Errorf("circuit breaker: %w", err),
			}
		}
		return nil, err
	}
	return resp, nil
}
