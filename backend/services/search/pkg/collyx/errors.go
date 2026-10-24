package collyx

import "errors"

var (
	// errSuppressed marks that Colly's OnError path ran but the failure was
	// intentionally ignored (status suppress or ErrorMapper returned nil).
	// It must not be returned to callers.
	errSuppressed = errors.New("suppressed error")

	errElementNotFound = errors.New("element not found")
	errEmptyValue      = errors.New("empty value")
)

// ExtractionError describes a failed required DOM extraction.
type ExtractionError struct {
	Path  string
	Cause error
}

func (e *ExtractionError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Cause == nil {
		return e.Path
	}
	if e.Path == "" {
		return e.Cause.Error()
	}
	return e.Path + ": " + e.Cause.Error()
}

func (e *ExtractionError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Cause
}
