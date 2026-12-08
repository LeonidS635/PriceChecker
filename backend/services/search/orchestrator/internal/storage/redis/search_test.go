//go:build integration

package redis_test

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRepository_CreateSearch(t *testing.T) {
	t.Parallel()

	t.Run("stores_metadata_and_initializes_result_storage_with_expiration", func(t *testing.T) {
		t.Parallel()

		repository, commands, id := newTestRepository(t)
		var (
			ctx      = t.Context()
			deadline = time.Now().Add(time.Hour).Truncate(time.Millisecond)
			fields   = map[string]string{"user_id": "owner", "tasks": "[]"}
		)

		err := repository.CreateSearch(ctx, id, fields, deadline)

		require.NoError(t, err)

		got, err := repository.GetSearch(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, fields, got)

		kind, err := commands.Type(ctx, searchKeys(id)[1]).Result()
		require.NoError(t, err)
		assert.Equal(t, "stream", kind)
		length, err := commands.XLen(ctx, searchKeys(id)[1]).Result()
		require.NoError(t, err)
		assert.Zero(t, length)
		assertExpiration(t, commands, id, deadline)
	})

	t.Run("rejects_recreation_without_erasing_results", func(t *testing.T) {
		t.Parallel()

		repository, commands, id := newTestRepository(t)
		ctx, cancel := context.WithTimeout(t.Context(), redisTestTimeout)
		t.Cleanup(cancel)
		var (
			deadline = time.Now().Add(time.Hour).Truncate(time.Millisecond)
			fields   = map[string]string{"user_id": "original"}
		)
		require.NoError(t, repository.CreateSearch(ctx, id, fields, deadline))
		require.NoError(t, repository.AppendResult(ctx, id, "task-1", []byte("original result")))

		err := repository.CreateSearch(ctx, id, map[string]string{"user_id": "replacement"}, deadline.Add(time.Hour))

		assert.ErrorContains(t, err, "search already exists")

		got, err := repository.GetSearch(ctx, id)
		require.NoError(t, err)
		assert.Equal(t, fields, got)
		results, err := repository.ReadResults(ctx, id, "")
		require.NoError(t, err)
		require.Len(t, results, 1)
		assert.Equal(t, []byte("original result"), results[0].Payload)
		assertExpiration(t, commands, id, deadline)
	})
}

func TestRepository_GetSearch(t *testing.T) {
	t.Parallel()

	repository, _, id := newTestRepository(t)

	got, err := repository.GetSearch(t.Context(), id)

	require.NoError(t, err)
	assert.Empty(t, got)
}
