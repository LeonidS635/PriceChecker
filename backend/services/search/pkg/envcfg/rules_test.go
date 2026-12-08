package envcfg

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMin(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		value   time.Duration
		wantErr string
	}{
		{
			name:    "rejects_value_below_minimum",
			value:   time.Millisecond - time.Nanosecond,
			wantErr: "must be at least 1ms",
		},
		{
			name:  "accepts_minimum",
			value: time.Millisecond,
		},
		{
			name:  "accepts_value_above_minimum",
			value: time.Millisecond + time.Nanosecond,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			validate := Min(time.Millisecond)

			err := validate(tc.value)

			if tc.wantErr != "" {
				assert.EqualError(t, err, tc.wantErr)

				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestMax(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		value   int
		wantErr string
	}{
		{
			name:  "accepts_value_below_maximum",
			value: 9,
		},
		{
			name:  "accepts_maximum",
			value: 10,
		},
		{
			name:    "rejects_value_above_maximum",
			value:   11,
			wantErr: "must be at most 10",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			validate := Max(10)

			err := validate(tc.value)

			if tc.wantErr != "" {
				assert.EqualError(t, err, tc.wantErr)

				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestRange(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		minimum int
		maximum int
		value   int
		wantErr string
	}{
		{
			name:    "accepts_lower_bound",
			minimum: 1,
			maximum: 3,
			value:   1,
		},
		{
			name:    "accepts_interior_value",
			minimum: 1,
			maximum: 3,
			value:   2,
		},
		{
			name:    "accepts_upper_bound",
			minimum: 1,
			maximum: 3,
			value:   3,
		},
		{
			name:    "accepts_single_value_range",
			minimum: 2,
			maximum: 2,
			value:   2,
		},
		{
			name:    "rejects_value_below_range",
			minimum: 1,
			maximum: 3,
			value:   0,
			wantErr: "must be between 1 and 3 (inclusive)",
		},
		{
			name:    "rejects_value_above_range",
			minimum: 1,
			maximum: 3,
			value:   4,
			wantErr: "must be between 1 and 3 (inclusive)",
		},
		{
			name:    "rejects_reversed_bounds",
			minimum: 3,
			maximum: 1,
			value:   2,
			wantErr: "invalid range: minimum 3 must not exceed maximum 1",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			validate := Range(tc.minimum, tc.maximum)

			err := validate(tc.value)

			if tc.wantErr != "" {
				assert.EqualError(t, err, tc.wantErr)

				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestNotEmpty(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		value   string
		wantErr error
	}{
		{
			name:    "rejects_empty_string",
			value:   "",
			wantErr: errEmptyString,
		},
		{
			name:  "accepts_nonempty_string",
			value: "value",
		},
		{
			name:  "accepts_whitespace",
			value: " \t\n",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			validate := NotEmpty()

			err := validate(tc.value)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)

				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestUnique(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name    string
		values  []string
		wantErr string
	}{
		{
			name:   "accepts_nil_slice",
			values: nil,
		},
		{
			name:   "accepts_empty_slice",
			values: []string{},
		},
		{
			name:   "accepts_distinct_values",
			values: []string{"b", "a", "c"},
		},
		{
			name:   "compares_exact_values",
			values: []string{"a", "A", " a "},
		},
		{
			name:    "reports_adjacent_duplicate",
			values:  []string{"a", "a"},
			wantErr: "item 2: duplicate value a (first at item 1)",
		},
		{
			name:    "reports_first_occurrence",
			values:  []string{"a", "b", "c", "b"},
			wantErr: "item 4: duplicate value b (first at item 2)",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				values   = slices.Clone(tc.values)
				validate = Unique[string]()
			)

			err := validate(values)

			assert.Equal(t, tc.values, values)
			if tc.wantErr != "" {
				assert.EqualError(t, err, tc.wantErr)

				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestCheckRules(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		rules       []rule[int]
		wantErr     error
		wantMessage string
	}{
		{
			name: "accepts_no_rules",
		},
		{
			name:  "accepts_valid_value",
			rules: []rule[int]{Min(1), Max(3)},
		},
		{
			name:        "reports_nil_rule_index",
			rules:       []rule[int]{Min(1), nil},
			wantErr:     errNilValidationRule,
			wantMessage: "rule 2:",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := checkRules(2, tc.rules)

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				assert.ErrorContains(t, err, tc.wantMessage)

				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestCheckRules_CollectsErrorsAfterNil(t *testing.T) {
	t.Parallel()

	var (
		firstErr = errors.New("first constraint failed")
		lastErr  = errors.New("last constraint failed")
		rules    = []rule[int]{
			func(int) error { return firstErr },
			nil,
			func(int) error { return lastErr },
		}
	)

	err := checkRules(2, rules)

	assert.ErrorIs(t, err, firstErr)
	assert.ErrorIs(t, err, errNilValidationRule)
	assert.ErrorIs(t, err, lastErr)
}
