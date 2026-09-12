package policy

import "github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/internal/failures"

const (
	ErrTypeAuth        = failures.ErrTypeAuth
	ErrTypeForbidden   = failures.ErrTypeForbidden
	ErrTypeRateLimited = failures.ErrTypeRateLimited
	ErrTypeUnavailable = failures.ErrTypeUnavailable
	ErrTypeClient4xx   = failures.ErrTypeClient4xx
)

type Errors []failures.IErrType
