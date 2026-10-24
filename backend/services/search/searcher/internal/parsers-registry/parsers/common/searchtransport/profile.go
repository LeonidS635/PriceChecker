package searchtransport

import (
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/policy"
)

var Profile = resilience.NewProfile("default-search",
	resilience.WithRetry(policy.Retry{
		MaxRetries:        3,
		BaseDelay:         500 * time.Millisecond,
		MaxDelay:          5 * time.Second,
		JitterFrac:        0.2,
		RespectRetryAfter: true,
		RetryOn:           policy.Errors{policy.ErrTypeUnavailable, policy.ErrTypeRateLimited},
		TotalTimeout:      90 * time.Second,
	}),
	resilience.WithRateLimit(policy.Ratelimit{
		RPS:         2,
		Burst:       5,
		MaxParallel: 5,
		StartJitter: 100 * time.Millisecond,
	}),
	resilience.WithBreaker(policy.Breaker{
		Threshold:   5,
		Cooldown:    time.Minute,
		HalfOpenMax: 2,
		TripOn:      policy.Errors{policy.ErrTypeUnavailable, policy.ErrTypeRateLimited},
	}),
)
