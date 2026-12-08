package envcfg

import (
	"errors"
	"fmt"
	"strings"
)

type reader struct {
	prefix string
	errs   []error
}

// New creates a reader of environment variables with common prefix separated from variable names by "_".
func New(prefix string) *reader {
	if prefix != "" && !strings.HasSuffix(prefix, "_") {
		prefix += "_"
	}

	return &reader{prefix: prefix}
}

// Err returns the collected configuration errors.
func (r *reader) Err() error {
	return errors.Join(r.errs...)
}

// Get reads an environment variable or defaultValue.
func (r *reader) Get[T value](name string, defaultValue T, rules ...rule[T]) T {
	value, err := r.read(name, defaultValue, false, rules)

	return r.collectResult(name, value, err)
}

// Required reads an environment variable that must be set.
func (r *reader) Required[T value](name string, rules ...rule[T]) T {
	var zero T
	value, err := r.read(name, zero, true, rules)

	return r.collectResult(name, value, err)
}

// GetAs reads an environment variable or defaultValue, then converts it with the provided function.
func (r *reader) GetAs[A value, B any](name string, defaultValue A, convert func(A) (B, error), rules ...rule[A]) B {
	value, err := r.readAs(name, defaultValue, false, convert, rules)

	return r.collectResult(name, value, err)
}

// RequiredAs reads an environment variable that must be set, then converts it with the provided function.
func (r *reader) RequiredAs[A value, B any](name string, convert func(A) (B, error), rules ...rule[A]) B {
	var zero A
	value, err := r.readAs(name, zero, true, convert, rules)

	return r.collectResult(name, value, err)
}

// collectResult returns value on success; otherwise it records the field error and returns zero.
func (r *reader) collectResult[T any](name string, value T, err error) T {
	if err != nil {
		r.errs = append(r.errs, fmt.Errorf("%s%s: %w", r.prefix, name, err))

		var zero T
		return zero
	}

	return value
}
