package configs

import (
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/internal/failures"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/policy"
)

type Retry struct {
	MaxRetries        int
	BaseDelay         time.Duration
	MaxDelay          time.Duration
	JitterFrac        float64
	RespectRetryAfter bool
	RetryOn           []failures.ErrType
	TotalTimeout      time.Duration
}

func RetryFromPolicy(p policy.Retry) Retry {
	retryOn := make([]failures.ErrType, 0, len(p.RetryOn))
	for _, e := range p.RetryOn {
		if e, ok := e.(failures.ErrType); ok {
			retryOn = append(retryOn, e)
		}
	}

	return Retry{
		MaxRetries:        p.MaxRetries,
		BaseDelay:         p.BaseDelay,
		MaxDelay:          p.MaxDelay,
		JitterFrac:        p.JitterFrac,
		RespectRetryAfter: p.RespectRetryAfter,
		RetryOn:           retryOn,
		TotalTimeout:      p.TotalTimeout,
	}
}

func (c Retry) Validate() error {
	if c.MaxRetries < 0 {
		return fmt.Errorf("Retry: MaxRetries must be >= 0, got %d", c.MaxRetries)
	}
	if c.BaseDelay < 0 {
		return fmt.Errorf("Retry: BaseDelay must be >= 0, got %v", c.BaseDelay)
	}
	if c.MaxDelay < 0 {
		return fmt.Errorf("Retry: MaxDelay must be >= 0, got %v", c.MaxDelay)
	}
	if c.MaxDelay < c.BaseDelay {
		return fmt.Errorf("Retry: MaxDelay (%v) must be >= BaseDelay (%v)", c.MaxDelay, c.BaseDelay)
	}
	if c.JitterFrac < 0 || c.JitterFrac > 1 {
		return fmt.Errorf("Retry: JitterFrac must be in [0, 1], got %v", c.JitterFrac)
	}
	if c.TotalTimeout < 0 {
		return fmt.Errorf("Retry: TotalTimeout must be >= 0, got %v", c.TotalTimeout)
	}
	for _, e := range c.RetryOn {
		if !isRetryableError(e) {
			return fmt.Errorf("Retry: RetryOn may only contain retryable errors, got %v", e)
		}
	}
	return nil
}

func (c Retry) ShouldRetry(resp *http.Response, err error) bool {
	class := failures.Classify(resp, err)
	return slices.Contains(c.RetryOn, class)
}

func isRetryableError(e failures.ErrType) bool {
	return e == failures.ErrTypeUnavailable || e == failures.ErrTypeRateLimited
}
