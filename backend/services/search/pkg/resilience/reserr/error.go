package reserr

import (
	"errors"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/internal/failures"
)

var (
	// ErrCircuitBreakerOpen is returned when the circuit breaker rejects a request.
	ErrCircuitBreakerOpen = errors.New("circuit breaker open")
	// ErrRetryBudgetExceeded is returned when the retry time budget is exhausted.
	ErrRetryBudgetExceeded = errors.New("retry budget exceeded")
)

// IsTransportFailure reports whether err is a transient network failure.
func IsTransportFailure(err error) bool {
	return failures.Classify(nil, err) == failures.ErrTypeUnavailable
}
