package envcfg

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMap(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		values    []int
		want      []string
		wantCalls []int
		wantErr   string
	}{
		{
			name:   "preserves_nil_slice",
			values: nil,
			want:   nil,
		},
		{
			name:   "preserves_empty_slice",
			values: []int{},
			want:   []string{},
		},
		{
			name:      "converts_in_order",
			values:    []int{3, 1, 2},
			want:      []string{"3", "1", "2"},
			wantCalls: []int{3, 1, 2},
		},
		{
			name:      "preserves_duplicates",
			values:    []int{2, 2},
			want:      []string{"2", "2"},
			wantCalls: []int{2, 2},
		},
		{
			name:      "stops_at_first_conversion_error",
			values:    []int{1, -2, 3},
			wantCalls: []int{1, -2},
			wantErr:   "item 2: negative value",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				values        = slices.Clone(tc.values)
				conversionErr = errors.New("negative value")
				calls         []int
			)
			convert := Map(func(value int) (string, error) {
				calls = append(calls, value)
				if value < 0 {
					return "partial result", conversionErr
				}

				return strconv.Itoa(value), nil
			})

			got, err := convert(values)

			assert.Equal(t, tc.want, got)
			assert.Equal(t, tc.wantCalls, calls)
			assert.Equal(t, tc.values, values)
			if tc.wantErr != "" {
				require.ErrorIs(t, err, conversionErr)
				assert.EqualError(t, err, tc.wantErr)

				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestMap_NilConverter(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		values []int
	}{
		{
			name:   "rejects_nil_converter_for_nil_slice",
			values: nil,
		},
		{
			name:   "rejects_nil_converter_for_empty_slice",
			values: []int{},
		},
		{
			name:   "rejects_nil_converter_for_nonempty_slice",
			values: []int{1},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				values  = slices.Clone(tc.values)
				convert = Map[int, string](nil)
			)

			got, err := convert(values)

			assert.ErrorIs(t, err, errNilConversionFunc)
			assert.Nil(t, got)
		})
	}
}
