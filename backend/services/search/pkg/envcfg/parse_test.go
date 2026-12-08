package envcfg

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type parseTestCase[T value] struct {
	name    string
	raw     string
	want    T
	wantErr string
}

func testParseValue[T value](t *testing.T, testCases []parseTestCase[T]) {
	t.Helper()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseValue[T](tc.raw)

			if tc.wantErr != "" {
				require.Error(t, err)
				assert.ErrorContains(t, err, tc.wantErr)

				return
			}

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestParseValue_String(t *testing.T) {
	t.Parallel()

	testCases := []parseTestCase[string]{
		{
			name: "returns_empty_string",
			raw:  "",
			want: "",
		},
		{
			name: "trims_surrounding_whitespace",
			raw:  "\t value \r\n\u00a0",
			want: "value",
		},
		{
			name: "preserves_internal_whitespace",
			raw:  " first \n second ",
			want: "first \n second",
		},
		{
			name: "preserves_commas_in_scalar",
			raw:  "a,b",
			want: "a,b",
		},
	}

	testParseValue(t, testCases)
}

func TestParseValue_Int(t *testing.T) {
	t.Parallel()

	testCases := []parseTestCase[int]{
		{
			name: "trims_surrounding_whitespace",
			raw:  " 42\n",
			want: 42,
		},
		{
			name: "accepts_zero",
			raw:  "0",
			want: 0,
		},
		{
			name: "accepts_negative_value",
			raw:  "-12",
			want: -12,
		},
		{
			name: "accepts_explicit_positive_sign",
			raw:  "+12",
			want: 12,
		},
		{
			name: "uses_decimal_for_leading_zero",
			raw:  "010",
			want: 10,
		},
		{
			name:    "rejects_empty_value",
			raw:     "",
			wantErr: "invalid syntax",
		},
		{
			name:    "rejects_whitespace_value",
			raw:     " \n",
			wantErr: "invalid syntax",
		},
		{
			name:    "rejects_fraction",
			raw:     "1.5",
			wantErr: "invalid syntax",
		},
		{
			name:    "rejects_hexadecimal",
			raw:     "0x10",
			wantErr: "invalid syntax",
		},
		{
			name:    "rejects_overflow",
			raw:     "999999999999999999999999999999",
			wantErr: "value out of range",
		},
	}

	testParseValue(t, testCases)
}

func TestParseValue_Duration(t *testing.T) {
	t.Parallel()

	testCases := []parseTestCase[time.Duration]{
		{
			name: "trims_surrounding_whitespace",
			raw:  " 500ms\n",
			want: 500 * time.Millisecond,
		},
		{
			name: "accepts_compound_duration",
			raw:  "1m30s",
			want: 90 * time.Second,
		},
		{
			name: "accepts_fractional_duration",
			raw:  "1.5s",
			want: 1500 * time.Millisecond,
		},
		{
			name: "accepts_zero",
			raw:  "0",
			want: 0,
		},
		{
			name: "accepts_negative_duration",
			raw:  "-2s",
			want: -2 * time.Second,
		},
		{
			name:    "rejects_empty_value",
			raw:     "",
			wantErr: "invalid duration",
		},
		{
			name:    "rejects_missing_unit",
			raw:     "5",
			wantErr: "missing unit",
		},
		{
			name:    "rejects_unknown_unit",
			raw:     "1d",
			wantErr: "unknown unit",
		},
		{
			name:    "rejects_overflow",
			raw:     "999999999999999999999h",
			wantErr: "invalid duration",
		},
	}

	testParseValue(t, testCases)
}

func TestParseValue_StringList(t *testing.T) {
	t.Parallel()

	testCases := []parseTestCase[[]string]{
		{
			name: "returns_nil_for_empty_input",
			raw:  "",
			want: nil,
		},
		{
			name: "returns_nil_for_whitespace_input",
			raw:  " \n",
			want: nil,
		},
		{
			name: "trims_each_item",
			raw:  " beta, alpha \n",
			want: []string{"beta", "alpha"},
		},
		{
			name: "preserves_duplicates",
			raw:  "a,a",
			want: []string{"a", "a"},
		},
		{
			name: "leaves_empty_items_for_validation",
			raw:  "a, ,",
			want: []string{"a", "", ""},
		},
	}

	testParseValue(t, testCases)
}

func TestParseValue_IntList(t *testing.T) {
	t.Parallel()

	testCases := []parseTestCase[[]int]{
		{
			name: "returns_nil_for_empty_input",
			raw:  "",
			want: nil,
		},
		{
			name: "parses_items_in_order",
			raw:  " 3, -1, 0 ",
			want: []int{3, -1, 0},
		},
		{
			name: "preserves_equal_numeric_values",
			raw:  "1,01",
			want: []int{1, 1},
		},
		{
			name:    "reports_invalid_item_index",
			raw:     "1,bad,3",
			wantErr: "item 2:",
		},
		{
			name:    "rejects_empty_item",
			raw:     "1,,3",
			wantErr: "item 2:",
		},
		{
			name:    "rejects_trailing_separator",
			raw:     "1,",
			wantErr: "item 2:",
		},
	}

	testParseValue(t, testCases)
}

func TestParseValue_DurationList(t *testing.T) {
	t.Parallel()

	testCases := []parseTestCase[[]time.Duration]{
		{
			name: "returns_nil_for_empty_input",
			raw:  "",
			want: nil,
		},
		{
			name: "parses_items_in_order",
			raw:  " 2s, 500ms ",
			want: []time.Duration{2 * time.Second, 500 * time.Millisecond},
		},
		{
			name: "preserves_equal_durations",
			raw:  "1s,1000ms",
			want: []time.Duration{time.Second, time.Second},
		},
		{
			name:    "reports_invalid_item_index",
			raw:     "1s,bad,2s",
			wantErr: "item 2:",
		},
		{
			name:    "rejects_empty_item",
			raw:     "1s,,2s",
			wantErr: "item 2:",
		},
	}

	testParseValue(t, testCases)
}
