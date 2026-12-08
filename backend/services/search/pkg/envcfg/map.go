package envcfg

import "fmt"

// Map applies an element converter to a slice.
func Map[A, B any](convert func(A) (B, error)) func([]A) ([]B, error) {
	return func(values []A) ([]B, error) {
		if convert == nil {
			return nil, errNilConversionFunc
		}
		if values == nil {
			return nil, nil
		}

		result := make([]B, len(values))
		for i, value := range values {
			converted, err := convert(value)
			if err != nil {
				return nil, fmt.Errorf("item %d: %w", i+1, err)
			}
			result[i] = converted
		}

		return result, nil
	}
}
