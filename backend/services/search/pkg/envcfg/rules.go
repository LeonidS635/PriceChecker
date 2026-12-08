package envcfg

import (
	"cmp"
	"errors"
	"fmt"
)

type rule[T any] func(T) error

// Min requires value >= minimum.
func Min[T cmp.Ordered](minimum T) rule[T] {
	return func(value T) error {
		if value >= minimum {
			return nil
		}

		return fmt.Errorf("must be at least %v", minimum)
	}
}

// Max requires value <= maximum.
func Max[T cmp.Ordered](maximum T) rule[T] {
	return func(value T) error {
		if value <= maximum {
			return nil
		}

		return fmt.Errorf("must be at most %v", maximum)
	}
}

// Range requires a value within inclusive bounds.
func Range[T cmp.Ordered](minimum, maximum T) rule[T] {
	return func(value T) error {
		if !(minimum <= maximum) {
			return fmt.Errorf("invalid range: minimum %v must not exceed maximum %v", minimum, maximum)
		}

		if value >= minimum && value <= maximum {
			return nil
		}

		return fmt.Errorf("must be between %v and %v (inclusive)", minimum, maximum)
	}
}

// NotEmpty rejects an empty.
func NotEmpty() rule[string] {
	return func(value string) error {
		if value != "" {
			return nil
		}

		return errEmptyString
	}
}

// Unique rejects duplicate slice elements.
func Unique[T comparable]() rule[[]T] {
	return func(values []T) error {
		seen := make(map[T]int, len(values))
		for i, value := range values {
			if first, exists := seen[value]; exists {
				return fmt.Errorf("item %d: duplicate value %v (first at item %d)", i+1, value, first+1)
			}
			seen[value] = i
		}

		return nil
	}
}

func checkRules[T any](value T, rules []rule[T]) error {
	var errs []error
	for i, rule := range rules {
		if rule == nil {
			errs = append(errs, fmt.Errorf("rule %d: %w", i+1, errNilValidationRule))
			continue
		}

		if err := rule(value); err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}
