package envcfg

import (
	"errors"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Public API tests change the process environment and run sequentially.
func TestNew(t *testing.T) {
	testCases := []struct {
		name   string
		prefix string
		key    string
	}{
		{
			name:   "adds_separator",
			prefix: "ENVCFG_TEST",
			key:    "VALUE",
		},
		{
			name:   "reuses_existing_separator",
			prefix: "ENVCFG_TEST_",
			key:    "VALUE",
		},
		{
			name:   "accepts_empty_prefix",
			prefix: "",
			key:    "ENVCFG_TEST_VALUE",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("ENVCFG_TEST_VALUE", "42")
			e := New(tc.prefix)

			got := e.Get(tc.key, 7)

			require.NoError(t, e.Err())
			assert.Equal(t, 42, got)

			t.Setenv("ENVCFG_TEST_VALUE", "bad")

			got = e.Get(tc.key, 7)

			require.ErrorIs(t, e.Err(), strconv.ErrSyntax)
			assert.Zero(t, got)
			assert.ErrorContains(t, e.Err(), "ENVCFG_TEST_VALUE:")
		})
	}
}

func TestReader_Get(t *testing.T) {
	ruleErr := errors.New("constraint failed")
	testCases := []struct {
		name    string
		env     *string
		rules   []rule[int]
		want    int
		wantErr error
	}{
		{
			name: "returns_default",
			want: 7,
		},
		{
			name: "returns_env_value",
			env:  new("42"),
			want: 42,
		},
		{
			name:    "collects_rule_error",
			env:     new("42"),
			rules:   []rule[int]{func(int) error { return ruleErr }},
			wantErr: ruleErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			setEnvValue(t, "ENVCFG_TEST_VALUE", tc.env)
			e := New(testEnvPrefix)

			got := e.Get("VALUE", 7, tc.rules...)

			assert.Equal(t, tc.want, got)
			if tc.wantErr != nil {
				assert.ErrorIs(t, e.Err(), tc.wantErr)
				assert.ErrorContains(t, e.Err(), "ENVCFG_TEST_VALUE:")

				return
			}

			assert.NoError(t, e.Err())
		})
	}
}

func TestReader_Required(t *testing.T) {
	ruleErr := errors.New("constraint failed")
	testCases := []struct {
		name    string
		env     *string
		rules   []rule[string]
		want    string
		wantErr error
	}{
		{
			name: "returns_env_value",
			env:  new("value"),
			want: "value",
		},
		{
			name:    "collects_missing_variable_error",
			wantErr: errRequiredEnvNotSet,
		},
		{
			name:    "collects_rule_error",
			env:     new("value"),
			rules:   []rule[string]{func(string) error { return ruleErr }},
			wantErr: ruleErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			setEnvValue(t, "ENVCFG_TEST_VALUE", tc.env)
			e := New(testEnvPrefix)

			got := e.Required[string]("VALUE", tc.rules...)

			assert.Equal(t, tc.want, got)
			if tc.wantErr != nil {
				assert.ErrorIs(t, e.Err(), tc.wantErr)
				assert.ErrorContains(t, e.Err(), "ENVCFG_TEST_VALUE:")

				return
			}

			assert.NoError(t, e.Err())
		})
	}
}

func TestReader_GetAs(t *testing.T) {
	var (
		conversionErr = errors.New("conversion failed")
		ruleErr       = errors.New("constraint failed")
	)
	testCases := []struct {
		name          string
		env           *string
		conversionErr error
		rules         []rule[int]
		want          string
		wantErr       error
	}{
		{
			name: "returns_converted_default",
			want: "7",
		},
		{
			name:          "discards_partial_result_on_conversion_error",
			env:           new("42"),
			conversionErr: conversionErr,
			wantErr:       conversionErr,
		},
		{
			name:    "collects_rule_error",
			env:     new("42"),
			rules:   []rule[int]{func(int) error { return ruleErr }},
			wantErr: ruleErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			setEnvValue(t, "ENVCFG_TEST_VALUE", tc.env)
			e := New(testEnvPrefix)
			convert := func(value int) (string, error) {
				return strconv.Itoa(value), tc.conversionErr
			}

			got := e.GetAs("VALUE", 7, convert, tc.rules...)

			assert.Equal(t, tc.want, got)
			if tc.wantErr != nil {
				assert.ErrorIs(t, e.Err(), tc.wantErr)
				assert.ErrorContains(t, e.Err(), "ENVCFG_TEST_VALUE:")

				return
			}

			assert.NoError(t, e.Err())
		})
	}
}

func TestReader_RequiredAs(t *testing.T) {
	type label string

	ruleErr := errors.New("constraint failed")
	testCases := []struct {
		name    string
		env     *string
		rules   []rule[string]
		want    label
		wantErr error
	}{
		{
			name: "returns_converted_env_value",
			env:  new("value"),
			want: label("value"),
		},
		{
			name:    "collects_missing_variable_error",
			wantErr: errRequiredEnvNotSet,
		},
		{
			name:    "collects_rule_error",
			env:     new("value"),
			rules:   []rule[string]{func(string) error { return ruleErr }},
			wantErr: ruleErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			setEnvValue(t, "ENVCFG_TEST_VALUE", tc.env)
			e := New(testEnvPrefix)
			convert := func(value string) (label, error) {
				return label(value), nil
			}

			got := e.RequiredAs("VALUE", convert, tc.rules...)

			assert.Equal(t, tc.want, got)
			if tc.wantErr != nil {
				assert.ErrorIs(t, e.Err(), tc.wantErr)
				assert.ErrorContains(t, e.Err(), "ENVCFG_TEST_VALUE:")

				return
			}

			assert.NoError(t, e.Err())
		})
	}
}

func TestReader_Err(t *testing.T) {
	setEnvValue(t, "ENVCFG_TEST_MISSING", nil)
	t.Setenv("ENVCFG_TEST_INVALID", "bad")
	t.Setenv("ENVCFG_TEST_VALID", "42")
	e := New(testEnvPrefix)

	require.NoError(t, e.Err())

	e.Required[string]("MISSING")
	e.Required[int]("INVALID")
	err := e.Err()

	assert.ErrorIs(t, err, errRequiredEnvNotSet)
	assert.ErrorIs(t, err, strconv.ErrSyntax)
	assert.ErrorContains(t, err, "ENVCFG_TEST_MISSING:")
	assert.ErrorContains(t, err, "ENVCFG_TEST_INVALID:")

	var parseErr *strconv.NumError
	require.ErrorAs(t, err, &parseErr)
	assert.Equal(t, "bad", parseErr.Num)

	got := e.Required[int]("VALID")
	err = e.Err()

	assert.Equal(t, 42, got)
	assert.ErrorIs(t, err, errRequiredEnvNotSet)
	assert.ErrorIs(t, err, strconv.ErrSyntax)
	assert.NoError(t, New(testEnvPrefix).Err())
}
