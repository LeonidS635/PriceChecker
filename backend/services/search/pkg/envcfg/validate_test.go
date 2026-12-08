package envcfg

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type validationTestCase[T value] struct {
	name        string
	input       T
	required    bool
	wantErr     error
	wantMessage string
}

func testValidateValue[T value](t *testing.T, testCases []validationTestCase[T]) {
	t.Helper()

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := validateValue(tc.input, tc.required)

			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				if tc.wantMessage != "" {
					assert.ErrorContains(t, err, tc.wantMessage)
				}

				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestValidateValue_String(t *testing.T) {
	t.Parallel()

	testCases := []validationTestCase[string]{
		{
			name:  "accepts_empty_optional_string",
			input: "",
		},
		{
			name:     "rejects_empty_required_string",
			input:    "",
			required: true,
			wantErr:  errEmptyString,
		},
		{
			name:     "accepts_nonempty_required_string",
			input:    "value",
			required: true,
		},
		{
			name:     "treats_whitespace_as_nonempty",
			input:    " \n",
			required: true,
		},
	}

	testValidateValue(t, testCases)
}

func TestValidateValue_Int(t *testing.T) {
	t.Parallel()

	testCases := []validationTestCase[int]{
		{
			name:  "accepts_optional_integer",
			input: 42,
		},
		{
			name:     "accepts_required_zero",
			input:    0,
			required: true,
		},
		{
			name:     "accepts_negative_integer",
			input:    -1,
			required: true,
		},
	}

	testValidateValue(t, testCases)
}

func TestValidateValue_Duration(t *testing.T) {
	t.Parallel()

	testCases := []validationTestCase[time.Duration]{
		{
			name:  "accepts_optional_duration",
			input: time.Second,
		},
		{
			name:     "accepts_required_zero",
			input:    0,
			required: true,
		},
		{
			name:     "accepts_negative_duration",
			input:    -time.Second,
			required: true,
		},
	}

	testValidateValue(t, testCases)
}

func TestValidateValue_StringList(t *testing.T) {
	t.Parallel()

	testCases := []validationTestCase[[]string]{
		{
			name:  "accepts_nil_optional_list",
			input: nil,
		},
		{
			name:  "accepts_empty_optional_list",
			input: []string{},
		},
		{
			name:     "rejects_nil_required_list",
			input:    nil,
			required: true,
			wantErr:  errEmptyRequiredList,
		},
		{
			name:     "rejects_empty_required_list",
			input:    []string{},
			required: true,
			wantErr:  errEmptyRequiredList,
		},
		{
			name:        "rejects_empty_item_in_optional_list",
			input:       []string{"a", "", "b"},
			wantErr:     errEmptyString,
			wantMessage: "item 2:",
		},
		{
			name:     "accepts_whitespace_item",
			input:    []string{"a", " "},
			required: true,
		},
		{
			name:     "accepts_duplicate_items",
			input:    []string{"a", "a"},
			required: true,
		},
	}

	testValidateValue(t, testCases)
}

func TestValidateValue_IntList(t *testing.T) {
	t.Parallel()

	testCases := []validationTestCase[[]int]{
		{
			name:  "accepts_nil_optional_list",
			input: nil,
		},
		{
			name:     "rejects_empty_required_list",
			input:    []int{},
			required: true,
			wantErr:  errEmptyRequiredList,
		},
		{
			name:     "accepts_zero_negative_and_duplicate_items",
			input:    []int{0, -1, -1},
			required: true,
		},
	}

	testValidateValue(t, testCases)
}

func TestValidateValue_DurationList(t *testing.T) {
	t.Parallel()

	testCases := []validationTestCase[[]time.Duration]{
		{
			name:  "accepts_nil_optional_list",
			input: nil,
		},
		{
			name:     "rejects_empty_required_list",
			input:    []time.Duration{},
			required: true,
			wantErr:  errEmptyRequiredList,
		},
		{
			name:     "accepts_zero_negative_and_duplicate_items",
			input:    []time.Duration{0, -time.Second, -time.Second},
			required: true,
		},
	}

	testValidateValue(t, testCases)
}
