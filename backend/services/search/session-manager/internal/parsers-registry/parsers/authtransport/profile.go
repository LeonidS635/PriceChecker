package authtransport

import (
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/policy"
)

var LoginProfile = resilience.NewProfile("default-login",
	resilience.WithRetry(policy.Retry{
		MaxRetries:        1,
		BaseDelay:         3 * time.Second,
		MaxDelay:          30 * time.Second,
		JitterFrac:        0.2,
		RespectRetryAfter: true,
		RetryOn:           policy.Errors{policy.ErrTypeUnavailable, policy.ErrTypeRateLimited},
		TotalTimeout:      2 * time.Minute,
	}),
	resilience.WithRateLimit(policy.Ratelimit{
		RPS:         0.2,
		Burst:       1,
		MaxParallel: 1,
		StartJitter: 100 * time.Millisecond,
	}),
	resilience.WithBreaker(policy.Breaker{
		Threshold:   3,
		Cooldown:    5 * time.Minute,
		HalfOpenMax: 1,
		TripOn:      policy.Errors{policy.ErrTypeUnavailable, policy.ErrTypeRateLimited},
	}),
)

// TEMPORARY HERE
var SearchProfile = resilience.NewProfile("default-search",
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
