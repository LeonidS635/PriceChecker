package envcfg

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func parseValue[T value](text string) (T, error) {
	var (
		value T
		err   error
	)
	switch out := any(&value).(type) {
	case *string:
		*out, err = parseScalar[string](text)
	case *int:
		*out, err = parseScalar[int](text)
	case *time.Duration:
		*out, err = parseScalar[time.Duration](text)
	case *[]string:
		*out, err = parseList[string](text)
	case *[]int:
		*out, err = parseList[int](text)
	case *[]time.Duration:
		*out, err = parseList[time.Duration](text)
	}

	return value, err
}

func parseScalar[T scalar](text string) (T, error) {
	text = strings.TrimSpace(text)

	var (
		value T
		err   error
	)
	switch out := any(&value).(type) {
	case *string:
		*out = text
	case *int:
		*out, err = strconv.Atoi(text)
	case *time.Duration:
		*out, err = time.ParseDuration(text)
	}

	return value, err
}

func parseList[T scalar](text string) ([]T, error) {
	text = strings.TrimSpace(text)

	if text == "" {
		return nil, nil
	}

	items := strings.Split(text, ",")

	values := make([]T, len(items))
	for i, item := range items {
		value, err := parseScalar[T](item)
		if err != nil {
			return nil, fmt.Errorf("item %d: %w", i+1, err)
		}
		values[i] = value
	}

	return values, nil
}
