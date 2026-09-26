package configs

import (
	"fmt"
	"net/http"
	"slices"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/internal/failures"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/policy"
)

type Breaker struct {
	Name        string
	Threshold   uint32
	Cooldown    time.Duration
	HalfOpenMax uint32
	TripOn      []failures.ErrType
}

func BreakerFromPolicy(name string, p policy.Breaker) Breaker {
	tripOn := make([]failures.ErrType, 0, len(p.TripOn))
	for _, e := range p.TripOn {
		if e, ok := e.(failures.ErrType); ok {
			tripOn = append(tripOn, e)
		}
	}

	return Breaker{
		Name:        name,
		Threshold:   p.Threshold,
		Cooldown:    p.Cooldown,
		HalfOpenMax: p.HalfOpenMax,
		TripOn:      tripOn,
	}
}

func (c Breaker) Validate() error {
	if c.Threshold == 0 {
		return fmt.Errorf("Breaker: Threshold must be > 0")
	}
	if c.Cooldown <= 0 {
		return fmt.Errorf("Breaker: Cooldown must be > 0, got %v", c.Cooldown)
	}
	if c.HalfOpenMax == 0 {
		return fmt.Errorf("Breaker: HalfOpenMax must be > 0")
	}
	if len(c.TripOn) == 0 {
		return fmt.Errorf("Breaker: TripOn must contain at least one sentinel")
	}
	return nil
}

func (c Breaker) ShouldTrip(resp *http.Response, err error) bool {
	class := failures.Classify(resp, err)
	return slices.Contains(c.TripOn, class)
}
