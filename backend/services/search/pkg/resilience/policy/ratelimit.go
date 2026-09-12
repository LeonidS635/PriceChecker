package policy

import (
	"time"
)

// Ratelimit configures request rate limiting.
type Ratelimit struct {
	RPS         float64
	Burst       int
	MaxParallel int
	StartJitter time.Duration
}
