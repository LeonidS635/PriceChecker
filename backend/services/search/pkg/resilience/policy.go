package resilience

import (
	"fmt"
	"time"
)

type policy interface {
	clone() policy
	validate() error
}

// RateLimitPolicy configures token-bucket pacing and concurrency.
//
// Required: RPS, Burst, MaxParallel.
// Optional: StartJitter (0 = off; otherwise uniform sleep in [0, StartJitter]
// before the underlying RoundTrip).
type RateLimitPolicy struct {
	RPS         float64
	Burst       int
	MaxParallel int
	StartJitter time.Duration
}

func (p RateLimitPolicy) clone() policy {
	return RateLimitPolicy{
		RPS:         p.RPS,
		Burst:       p.Burst,
		MaxParallel: p.MaxParallel,
		StartJitter: p.StartJitter,
	}
}

func (p RateLimitPolicy) validate() error {
	if p.RPS <= 0 {
		return fmt.Errorf("RateLimitPolicy: RPS must be > 0, got %v", p.RPS)
	}
	if p.Burst < 1 {
		return fmt.Errorf("RateLimitPolicy: Burst must be >= 1, got %d", p.Burst)
	}
	if p.MaxParallel < 1 {
		return fmt.Errorf("RateLimitPolicy: MaxParallel must be >= 1, got %d", p.MaxParallel)
	}
	if p.StartJitter < 0 {
		return fmt.Errorf("RateLimitPolicy: StartJitter must be >= 0, got %v", p.StartJitter)
	}
	return nil
}

// RetryPolicy configures retries and the RoundTrip time budget.
//
// Required: MaxRetries, BaseDelay, MaxDelay, JitterFrac.
// Optional: RespectRetryAfter (bool), RetryOn (empty = no extra status codes),
// TotalTimeout (0 = no extra deadline).
type RetryPolicy struct {
	MaxRetries        int
	BaseDelay         time.Duration
	MaxDelay          time.Duration
	JitterFrac        float64
	RespectRetryAfter bool
	RetryOn           []int
	TotalTimeout      time.Duration
}

func (p RetryPolicy) clone() policy {
	retryOn := make([]int, len(p.RetryOn))
	copy(retryOn, p.RetryOn)
	return RetryPolicy{
		MaxRetries:        p.MaxRetries,
		BaseDelay:         p.BaseDelay,
		MaxDelay:          p.MaxDelay,
		JitterFrac:        p.JitterFrac,
		RespectRetryAfter: p.RespectRetryAfter,
		RetryOn:           retryOn,
		TotalTimeout:      p.TotalTimeout,
	}
}

func (p RetryPolicy) validate() error {
	if p.MaxRetries < 0 {
		return fmt.Errorf("RetryPolicy: MaxRetries must be >= 0, got %d", p.MaxRetries)
	}
	if p.BaseDelay < 0 {
		return fmt.Errorf("RetryPolicy: BaseDelay must be >= 0, got %v", p.BaseDelay)
	}
	if p.MaxDelay < 0 {
		return fmt.Errorf("RetryPolicy: MaxDelay must be >= 0, got %v", p.MaxDelay)
	}
	if p.MaxDelay < p.BaseDelay {
		return fmt.Errorf("RetryPolicy: MaxDelay (%v) must be >= BaseDelay (%v)", p.MaxDelay, p.BaseDelay)
	}
	if p.JitterFrac < 0 || p.JitterFrac > 1 {
		return fmt.Errorf("RetryPolicy: JitterFrac must be in [0, 1], got %v", p.JitterFrac)
	}
	if p.TotalTimeout < 0 {
		return fmt.Errorf("RetryPolicy: TotalTimeout must be >= 0, got %v", p.TotalTimeout)
	}
	for _, code := range p.RetryOn {
		if code < 100 || code > 599 {
			return fmt.Errorf("RetryPolicy: RetryOn contains invalid HTTP status %d", code)
		}
	}
	return nil
}

// BreakerPolicy configures the circuit breaker.
//
// Required: Threshold, Cooldown, HalfOpenMax, TripOn (non-empty).
// TripOn lists Class values counted as failures that may open the circuit.
type BreakerPolicy struct {
	Threshold   uint32
	Cooldown    time.Duration
	HalfOpenMax uint32
	TripOn      []Class
}

func (p BreakerPolicy) clone() policy {
	tripOn := make([]Class, len(p.TripOn))
	copy(tripOn, p.TripOn)
	return BreakerPolicy{
		Threshold:   p.Threshold,
		Cooldown:    p.Cooldown,
		HalfOpenMax: p.HalfOpenMax,
		TripOn:      tripOn,
	}
}

func (p BreakerPolicy) validate() error {
	if p.Threshold == 0 {
		return fmt.Errorf("BreakerPolicy: Threshold must be > 0")
	}
	if p.Cooldown <= 0 {
		return fmt.Errorf("BreakerPolicy: Cooldown must be > 0, got %v", p.Cooldown)
	}
	if p.HalfOpenMax == 0 {
		return fmt.Errorf("BreakerPolicy: HalfOpenMax must be > 0")
	}
	if len(p.TripOn) == 0 {
		return fmt.Errorf("BreakerPolicy: TripOn must contain at least one Class")
	}
	for _, c := range p.TripOn {
		switch c {
		case Transient, Auth, Blocked, Client4xx:
			// ok — failure classes the breaker may count
		case OK:
			return fmt.Errorf("BreakerPolicy: TripOn must not include OK")
		default:
			return fmt.Errorf("BreakerPolicy: TripOn contains unknown Class %v", c)
		}
	}
	return nil
}

func (p BreakerPolicy) shouldTrip(c Class) bool {
	for _, x := range p.TripOn {
		if x == c {
			return true
		}
	}
	return false
}
