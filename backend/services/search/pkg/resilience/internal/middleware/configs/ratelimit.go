package configs

import (
	"fmt"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/policy"
)

type Ratelimit struct {
	RPS         float64
	Burst       int
	MaxParallel int
	StartJitter time.Duration
}

func RatelimitFromPolicy(p policy.Ratelimit) Ratelimit {
	return Ratelimit{
		RPS:         p.RPS,
		Burst:       p.Burst,
		MaxParallel: p.MaxParallel,
		StartJitter: p.StartJitter,
	}
}

func (c Ratelimit) Validate() error {
	if c.RPS <= 0 {
		return fmt.Errorf("Ratelimit: RPS must be > 0, got %v", c.RPS)
	}
	if c.Burst < 1 {
		return fmt.Errorf("Ratelimit: Burst must be >= 1, got %d", c.Burst)
	}
	if c.MaxParallel < 1 {
		return fmt.Errorf("Ratelimit: MaxParallel must be >= 1, got %d", c.MaxParallel)
	}
	if c.StartJitter < 0 {
		return fmt.Errorf("Ratelimit: StartJitter must be >= 0, got %v", c.StartJitter)
	}
	return nil
}
