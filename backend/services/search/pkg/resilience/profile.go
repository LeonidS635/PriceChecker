package resilience

import "time"

const (
	priorityRetry     = 1
	priorityRateLimit = 2
	priorityBreaker   = 3
)

// Option configures a Profile layer. Priority is set by With* helpers.
type Option struct {
	priority int
	apply    func(*Profile)
}

type profileLayer struct {
	priority int
	policy   policy
}

// Profile is an opaque recipe of enabled transport layers.
type Profile struct {
	layers []profileLayer
}

func (p *Profile) setLayer(l profileLayer) {
	for i := range p.layers {
		if p.layers[i].priority == l.priority {
			p.layers[i] = l
			return
		}
	}
	p.layers = append(p.layers, l)
}

// NewProfile builds a Profile from options. Layer wrap order is fixed by
// option priority (retry → rate limit → breaker), not by call order.
func NewProfile(opts ...Option) Profile {
	var p Profile
	for _, opt := range opts {
		opt.apply(&p)
	}
	return p
}

// WithRetry enables the retry layer (innermost).
func WithRetry(p RetryPolicy) Option {
	return Option{
		priority: priorityRetry,
		apply: func(prof *Profile) {
			prof.setLayer(profileLayer{
				priority: priorityRetry,
				policy:   p.clone(),
			})
		},
	}
}

// WithRateLimit enables the rate-limit layer.
func WithRateLimit(p RateLimitPolicy) Option {
	return Option{
		priority: priorityRateLimit,
		apply: func(prof *Profile) {
			prof.setLayer(profileLayer{
				priority: priorityRateLimit,
				policy:   p.clone(),
			})
		},
	}
}

// WithBreaker enables the circuit-breaker layer (outermost).
func WithBreaker(p BreakerPolicy) Option {
	return Option{
		priority: priorityBreaker,
		apply: func(prof *Profile) {
			prof.setLayer(profileLayer{
				priority: priorityBreaker,
				policy:   p.clone(),
			})
		},
	}
}

// LoginProfile is a conservative default for authentication requests.
var (
	LoginProfile = NewProfile(
		WithRetry(RetryPolicy{
			MaxRetries:        1,
			BaseDelay:         3 * time.Second,
			MaxDelay:          30 * time.Second,
			JitterFrac:        0.2,
			RespectRetryAfter: true,
			RetryOn:           []int{408, 425, 429, 500, 502, 503, 504},
			TotalTimeout:      2 * time.Minute,
		}),
		WithRateLimit(RateLimitPolicy{
			RPS:         0.2,
			Burst:       1,
			MaxParallel: 1,
			StartJitter: 100 * time.Millisecond,
		}),
		WithBreaker(BreakerPolicy{
			Threshold:   3,
			Cooldown:    5 * time.Minute,
			HalfOpenMax: 1,
			TripOn:      []Class{Transient, Blocked},
		}),
	)
	LoginProfileName = "login-profile"
)

// SearchProfile is a milder default for search / browse traffic.
var (
	SearchProfile = NewProfile(
		WithRetry(RetryPolicy{
			MaxRetries:        3,
			BaseDelay:         500 * time.Millisecond,
			MaxDelay:          5 * time.Second,
			JitterFrac:        0.2,
			RespectRetryAfter: true,
			RetryOn:           []int{408, 425, 429, 500, 502, 503, 504},
			TotalTimeout:      90 * time.Second,
		}),
		WithRateLimit(RateLimitPolicy{
			RPS:         2,
			Burst:       5,
			MaxParallel: 5,
			StartJitter: 100 * time.Millisecond,
		}),
		WithBreaker(BreakerPolicy{
			Threshold:   5,
			Cooldown:    time.Minute,
			HalfOpenMax: 2,
			TripOn:      []Class{Transient, Blocked},
		}),
	)
	SearchProfileName = "search-profile"
)
