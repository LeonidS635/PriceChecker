package apperror

import (
	"errors"
	"fmt"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

var (
	ErrInvalidTask          = errors.New("invalid task")
	ErrUnauthorized         = errors.New("unauthorized")
	ErrUnavailable          = errors.New("unavailable")
	ErrUnexpectedStatusCode = errors.New("unexpected status code")
	ErrSiteChanged          = errors.New("upstream page structure changed")
	ErrUnsupportedSite      = errors.New("unsupported site")
	ErrInternal             = errors.New("internal error")
)

type Operation string

const (
	OperationEnsureSession Operation = "ensure session"
	OperationSearch        Operation = "search"
)

// Error preserves a stable application error.
type Error struct {
	Kind       error
	Operation  Operation
	SiteID     sites.ID
	StatusCode int
	Cause      error
}

func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}

	message := "application error"
	if e.Kind != nil {
		message = e.Kind.Error()
	}
	if e.Cause != nil {
		message = fmt.Sprintf("%s: %v", message, e.Cause)
	}
	if e.Operation == "" {
		return message
	}
	return fmt.Sprintf("%s %s: %s", e.SiteID.String(), e.Operation, message)
}

func (e *Error) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}

func (e *Error) Is(target error) bool {
	return e != nil && target == e.Kind
}
