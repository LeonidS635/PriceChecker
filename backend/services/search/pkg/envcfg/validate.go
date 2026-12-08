package envcfg

import (
	"fmt"
	"time"
)

func validateValue[T value](value T, required bool) error {
	switch value := any(value).(type) {
	case string:
		return validateScalar(value, required)
	case int:
		return validateScalar(value, required)
	case time.Duration:
		return validateScalar(value, required)
	case []string:
		return validateList(value, required)
	case []int:
		return validateList(value, required)
	case []time.Duration:
		return validateList(value, required)
	}

	return nil
}

func validateScalar[T scalar](value T, required bool) error {
	switch value := any(value).(type) {
	case string:
		if required && value == "" {
			return errEmptyString
		}
	case int, time.Duration:
		return nil
	}

	return nil
}

func validateList[T scalar](values []T, required bool) error {
	if required && len(values) == 0 {
		return errEmptyRequiredList
	}

	for i, value := range values {
		if err := validateScalar(value, true); err != nil {
			return fmt.Errorf("item %d: %w", i+1, err)
		}
	}

	return nil
}
