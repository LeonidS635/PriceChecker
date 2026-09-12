package policy

import (
	"time"
)

// Retry configures request retries.
type Retry struct {
	MaxRetries        int
	BaseDelay         time.Duration
	MaxDelay          time.Duration
	JitterFrac        float64
	RespectRetryAfter bool
	RetryOn           Errors
	TotalTimeout      time.Duration
}
