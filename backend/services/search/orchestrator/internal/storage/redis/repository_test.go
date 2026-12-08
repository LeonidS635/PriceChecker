package redis_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage/redis"
)

func TestNew(t *testing.T) {
	t.Parallel()

	t.Run("rejects_invalid_url", func(t *testing.T) {
		t.Parallel()

		got, err := redis.New(t.Context(), redis.Config{URL: "://invalid"})

		assert.ErrorContains(t, err, "parse URL")
		assert.Nil(t, got)
	})

	t.Run("rejects_expired_initialization_context", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithDeadline(t.Context(), time.Unix(1, 0))
		t.Cleanup(cancel)

		got, err := redis.New(ctx, redis.Config{URL: "redis://localhost:6379"})

		assert.ErrorIs(t, err, context.DeadlineExceeded)
		assert.Nil(t, got)
	})
}
