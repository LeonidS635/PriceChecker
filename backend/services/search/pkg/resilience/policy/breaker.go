package policy

import "time"

// Breaker configures the circuit breaker.
type Breaker struct {
	Threshold   uint32
	Cooldown    time.Duration
	HalfOpenMax uint32
	TripOn      Errors
}
