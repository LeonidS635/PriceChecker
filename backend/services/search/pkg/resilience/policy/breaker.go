package policy

import "time"

// Breaker configures the circuit breaker.
type Breaker struct {
	Name        string
	Threshold   uint32
	Cooldown    time.Duration
	HalfOpenMax uint32
	TripOn      Errors
}
