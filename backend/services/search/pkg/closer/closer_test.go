package closer_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/closer"
)

func TestCloser_Add(t *testing.T) {
	t.Parallel()

	t.Run("defers_callback_until_close", func(t *testing.T) {
		t.Parallel()

		var (
			cleanup closer.Closer
			calls   int
		)

		cleanup.Add(func() error {
			calls++
			return nil
		})

		assert.Zero(t, calls)

		err := cleanup.Close()

		assert.NoError(t, err)
		assert.Equal(t, 1, calls)
	})

	t.Run("ignores_nil_callbacks", func(t *testing.T) {
		t.Parallel()

		var cleanup closer.Closer

		cleanup.Add(nil)
		err := cleanup.Close()

		assert.NoError(t, err)
	})

	t.Run("ignores_callbacks_after_close", func(t *testing.T) {
		t.Parallel()

		var (
			cleanup closer.Closer
			calls   int
		)
		require.NoError(t, cleanup.Close())

		cleanup.Add(func() error {
			calls++
			return nil
		})
		err := cleanup.Close()

		assert.NoError(t, err)
		assert.Zero(t, calls)
	})

	t.Run("ignores_callbacks_registered_during_close", func(t *testing.T) {
		t.Parallel()

		var (
			cleanup   closer.Closer
			lateCalls int
		)
		cleanup.Add(func() error {
			cleanup.Add(func() error {
				lateCalls++
				return nil
			})
			return nil
		})

		err := cleanup.Close()

		assert.NoError(t, err)
		assert.Zero(t, lateCalls)

		err = cleanup.Close()

		assert.NoError(t, err)
		assert.Zero(t, lateCalls)
	})
}

func TestCloser_Close(t *testing.T) {
	t.Parallel()

	var (
		firstErr = errors.New("first cleanup failed")
		lastErr  = errors.New("last cleanup failed")
	)
	testCases := []struct {
		name           string
		callbackErrors []error
		wantCalls      []int
		wantErrors     []error
	}{
		{
			name: "closes_empty_closer",
		},
		{
			name:           "runs_callbacks_in_reverse_order",
			callbackErrors: []error{nil, nil, nil},
			wantCalls:      []int{2, 1, 0},
		},
		{
			name:           "returns_callback_error",
			callbackErrors: []error{firstErr},
			wantCalls:      []int{0},
			wantErrors:     []error{firstErr},
		},
		{
			name:           "combines_errors_and_continues_cleanup",
			callbackErrors: []error{firstErr, nil, lastErr},
			wantCalls:      []int{2, 1, 0},
			wantErrors:     []error{firstErr, lastErr},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				cleanup closer.Closer
				calls   []int
			)
			for i, callbackErr := range tc.callbackErrors {
				cleanup.Add(func() error {
					calls = append(calls, i)
					return callbackErr
				})
			}

			err := cleanup.Close()

			assert.Equal(t, tc.wantCalls, calls)
			if len(tc.wantErrors) == 0 {
				assert.NoError(t, err)
			} else {
				for _, wantErr := range tc.wantErrors {
					assert.ErrorIs(t, err, wantErr)
				}
			}
		})
	}
}

func TestCloser_Close_Repeated(t *testing.T) {
	t.Parallel()

	var (
		cleanup     closer.Closer
		callbackErr = errors.New("cleanup failed")
		calls       int
	)
	cleanup.Add(func() error {
		calls++
		return callbackErr
	})
	require.ErrorIs(t, cleanup.Close(), callbackErr)

	err := cleanup.Close()

	assert.NoError(t, err)
	assert.Equal(t, 1, calls)
}

func TestNoError(t *testing.T) {
	t.Parallel()

	t.Run("defers_function_until_callback_is_called", func(t *testing.T) {
		t.Parallel()

		calls := 0

		callback := closer.NoError(func() {
			calls++
		})

		require.NotNil(t, callback)
		assert.Zero(t, calls)

		err := callback()

		assert.NoError(t, err)
		assert.Equal(t, 1, calls)
	})

	t.Run("accepts_nil_function", func(t *testing.T) {
		t.Parallel()

		callback := closer.NoError(nil)

		require.NotNil(t, callback)
		assert.NoError(t, callback())
	})
}
