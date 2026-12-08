package envcfg

import (
	"errors"
	"os"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Read tests change the process environment, so they and their subtests run sequentially.
const testEnvPrefix = "ENVCFG_TEST"

func setEnvValue(t *testing.T, name string, value *string) {
	t.Helper()

	if value != nil {
		t.Setenv(name, *value)

		return
	}

	// Register restoration even when the test requires an absent variable.
	t.Setenv(name, "")
	require.NoError(t, os.Unsetenv(name))
}

func TestReader_Read(t *testing.T) {
	ruleErr := errors.New("value must be positive")
	testCases := []struct {
		name         string
		env          *string
		defaultValue int
		required     bool
		want         int
		wantErr      error
	}{
		{
			name:         "uses_default_when_unset",
			defaultValue: 7,
			want:         7,
		},
		{
			name:         "parses_env_value",
			env:          new(" 42\n"),
			defaultValue: 7,
			want:         42,
		},
		{
			name:         "rejects_missing_required_variable_despite_default",
			defaultValue: 7,
			required:     true,
			wantErr:      errRequiredEnvNotSet,
		},
		{
			name:     "reads_required_variable",
			env:      new("42"),
			required: true,
			want:     42,
		},
		{
			name:         "validates_default_with_rules",
			defaultValue: 0,
			wantErr:      ruleErr,
		},
		{
			name:         "env_overrides_invalid_default",
			env:          new("2"),
			defaultValue: 0,
			want:         2,
		},
		{
			name:         "rejects_empty_env_value_instead_of_using_default",
			env:          new(""),
			defaultValue: 7,
			wantErr:      strconv.ErrSyntax,
		},
		{
			name:         "validates_env_value_with_rules",
			env:          new("0"),
			defaultValue: 7,
			wantErr:      ruleErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			setEnvValue(t, "ENVCFG_TEST_VALUE", tc.env)
			e := New(testEnvPrefix)
			validate := func(value int) error {
				if value <= 0 {
					return ruleErr
				}

				return nil
			}

			got, err := e.read("VALUE", tc.defaultValue, tc.required, []rule[int]{validate})

			assert.Equal(t, tc.want, got)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)

				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestReader_Read_StringDefaults(t *testing.T) {
	testCases := []struct {
		name         string
		env          *string
		defaultValue string
		want         string
	}{
		{
			name:         "preserves_default_whitespace",
			defaultValue: " value\n",
			want:         " value\n",
		},
		{
			name:         "trims_env_whitespace",
			env:          new(" value\n"),
			defaultValue: "fallback",
			want:         "value",
		},
		{
			name:         "uses_empty_env_string_instead_of_default",
			env:          new(" \n"),
			defaultValue: "fallback",
			want:         "",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			setEnvValue(t, "ENVCFG_TEST_VALUE", tc.env)
			e := New(testEnvPrefix)

			got, err := e.read("VALUE", tc.defaultValue, false, nil)

			require.NoError(t, err)
			assert.Equal(t, tc.want, got)
		})
	}
}

func TestReader_Read_List(t *testing.T) {
	testCases := []struct {
		name         string
		env          *string
		defaultValue []string
		want         []string
		wantErr      error
	}{
		{
			name:         "preserves_default_items",
			defaultValue: []string{"b", " a ", " "},
			want:         []string{"b", " a ", " "},
		},
		{
			name:         "validates_default_items",
			defaultValue: []string{"a", ""},
			wantErr:      errEmptyString,
		},
		{
			name:    "validates_parsed_items",
			env:     new("a, ,b"),
			wantErr: errEmptyString,
		},
		{
			name:         "uses_empty_env_list_instead_of_default",
			env:          new(" \n"),
			defaultValue: []string{"fallback"},
			want:         nil,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			setEnvValue(t, "ENVCFG_TEST_VALUE", tc.env)
			e := New(testEnvPrefix)

			got, err := e.read("VALUE", tc.defaultValue, false, nil)

			assert.Equal(t, tc.want, got)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)

				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestReader_Read_SkipsRulesOnError(t *testing.T) {
	testCases := []struct {
		name    string
		env     string
		wantErr error
	}{
		{
			name:    "parse_error",
			env:     "1,bad",
			wantErr: strconv.ErrSyntax,
		},
		{
			name:    "base_validation_error",
			env:     " \n",
			wantErr: errEmptyRequiredList,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ENVCFG_TEST_VALUE", tc.env)
			var (
				e     = New(testEnvPrefix)
				calls int
			)
			validate := func([]int) error {
				calls++

				return nil
			}

			got, err := e.read("VALUE", []int(nil), true, []rule[[]int]{validate})

			assert.ErrorIs(t, err, tc.wantErr)
			assert.Nil(t, got)
			assert.Zero(t, calls)
		})
	}
}

func TestReader_Read_UniqueParsedValues(t *testing.T) {
	t.Setenv("ENVCFG_TEST_VALUE", "1,01")
	e := New(testEnvPrefix)

	got, err := e.read("VALUE", []int(nil), true, nil)

	require.NoError(t, err)
	assert.Equal(t, []int{1, 1}, got)

	got, err = e.read("VALUE", []int(nil), true, []rule[[]int]{Unique[int]()})

	assert.Error(t, err)
	assert.Nil(t, got)
}

func TestReader_ReadAs(t *testing.T) {
	var (
		ruleErr       = errors.New("value must be positive")
		conversionErr = errors.New("unsupported value")
	)
	testCases := []struct {
		name             string
		env              *string
		defaultValue     int
		required         bool
		conversionResult string
		conversionErr    error
		want             string
		wantInputs       []int
		wantErr          error
	}{
		{
			name:             "converts_default",
			defaultValue:     7,
			conversionResult: "converted default",
			want:             "converted default",
			wantInputs:       []int{7},
		},
		{
			name:             "converts_required_env_value",
			env:              new("42"),
			defaultValue:     7,
			required:         true,
			conversionResult: "converted env",
			want:             "converted env",
			wantInputs:       []int{42},
		},
		{
			name:         "skips_conversion_for_missing_required_variable",
			defaultValue: 7,
			required:     true,
			wantErr:      errRequiredEnvNotSet,
		},
		{
			name:         "skips_conversion_after_rule_error",
			env:          new("0"),
			defaultValue: 7,
			wantErr:      ruleErr,
		},
		{
			name:             "returns_converter_result_and_error",
			env:              new("42"),
			defaultValue:     7,
			conversionResult: "partial result",
			conversionErr:    conversionErr,
			want:             "partial result",
			wantInputs:       []int{42},
			wantErr:          conversionErr,
		},
		{
			name:       "accepts_empty_converted_result",
			env:        new("42"),
			required:   true,
			wantInputs: []int{42},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			setEnvValue(t, "ENVCFG_TEST_VALUE", tc.env)
			var (
				e      = New(testEnvPrefix)
				inputs []int
			)
			convert := func(value int) (string, error) {
				inputs = append(inputs, value)

				return tc.conversionResult, tc.conversionErr
			}
			validate := func(value int) error {
				if value <= 0 {
					return ruleErr
				}

				return nil
			}

			got, err := e.readAs("VALUE", tc.defaultValue, tc.required, convert, []rule[int]{validate})

			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.wantInputs, inputs)
			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)

				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestReader_ReadAs_NilConverter(t *testing.T) {
	t.Setenv("ENVCFG_TEST_VALUE", "1")
	e := New(testEnvPrefix)

	got, err := e.readAs[int, string]("VALUE", 7, false, nil, nil)

	assert.ErrorIs(t, err, errNilConversionFunc)
	assert.Empty(t, got)
}
