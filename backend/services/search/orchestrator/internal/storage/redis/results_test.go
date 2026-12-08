//go:build integration

package redis_test

import (
	"context"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage"
)

func TestRepository_AppendResult(t *testing.T) {
	t.Parallel()

	t.Run("keeps_first_result_per_task_without_extending_expiration", func(t *testing.T) {
		t.Parallel()

		repository, commands, id := newTestRepository(t)
		var (
			ctx      = t.Context()
			deadline = time.Now().Add(time.Hour).Truncate(time.Millisecond)
			keys     = searchKeys(id)
		)
		require.NoError(t, repository.CreateSearch(ctx, id, map[string]string{"user_id": "owner"}, deadline))

		require.NoError(t, repository.AppendResult(ctx, id, "task-1", []byte("first\x00payload")))
		require.NoError(t, repository.AppendResult(ctx, id, "task-1", []byte("duplicate")))
		require.NoError(t, repository.AppendResult(ctx, id, "task-2", []byte("second payload")))

		entries, err := commands.XRange(ctx, keys[1], "-", "+").Result()
		require.NoError(t, err)
		require.Len(t, entries, 2)

		assert.Equal(t, map[string]any{"payload": "first\x00payload"}, entries[0].Values)
		assert.Equal(t, map[string]any{"payload": "second payload"}, entries[1].Values)
		index, err := commands.HGetAll(ctx, keys[2]).Result()
		require.NoError(t, err)
		assert.Equal(t, map[string]string{"_init": "1", "task-1": entries[0].ID, "task-2": entries[1].ID}, index)
		assertExpiration(t, commands, id, deadline)
	})

	t.Run("does_not_recreate_expired_search", func(t *testing.T) {
		t.Parallel()

		repository, commands, id := newTestRepository(t)
		ctx := t.Context()
		require.NoError(t, repository.CreateSearch(ctx, id, map[string]string{"user_id": "owner"}, time.Now().Add(time.Hour)))
		for _, key := range searchKeys(id) {
			require.NoError(t, commands.PExpireAt(ctx, key, time.Unix(1, 0)).Err())
		}

		err := repository.AppendResult(ctx, id, "task-1", []byte("late result"))

		require.NoError(t, err)
		count, err := commands.Exists(ctx, searchKeys(id)...).Result()
		require.NoError(t, err)
		assert.Zero(t, count)
	})
}

func TestRepository_ReadResults(t *testing.T) {
	t.Parallel()

	t.Run("reads_ordered_batches_and_resumes_after_cursor", func(t *testing.T) {
		t.Parallel()

		repository, commands, id := newTestRepository(t)
		ctx, cancel := context.WithTimeout(t.Context(), redisTestTimeout)
		t.Cleanup(cancel)
		require.NoError(t, repository.CreateSearch(ctx, id, map[string]string{"user_id": "owner"}, time.Now().Add(time.Hour)))
		for i := range 65 {
			require.NoError(t, repository.AppendResult(ctx, id, strconv.Itoa(i), []byte(fmt.Sprintf("payload-%d", i))))
		}
		stored, err := commands.XRange(ctx, searchKeys(id)[1], "-", "+").Result()
		require.NoError(t, err)
		require.Len(t, stored, 65)

		first, err := repository.ReadResults(ctx, id, "")

		require.NoError(t, err)
		require.Len(t, first, 64)
		for i, entry := range first {
			assert.Equal(t, storage.ResultEntry{Cursor: stored[i].ID, Payload: []byte(fmt.Sprintf("payload-%d", i))}, entry)
		}

		second, err := repository.ReadResults(ctx, id, first[len(first)-1].Cursor)

		require.NoError(t, err)
		assert.Equal(t, []storage.ResultEntry{{Cursor: stored[64].ID, Payload: []byte("payload-64")}}, second)
	})

	t.Run("unblocks_when_result_arrives", func(t *testing.T) {
		t.Parallel()

		repository, commands, id := newTestRepository(t)
		ctx, cancel := context.WithTimeout(t.Context(), redisTestTimeout)
		t.Cleanup(cancel)
		require.NoError(t, repository.CreateSearch(ctx, id, map[string]string{"user_id": "owner"}, time.Now().Add(time.Hour)))

		type outcome struct {
			entries []storage.ResultEntry
			err     error
		}
		finished := make(chan outcome, 1)
		go func() {
			entries, err := repository.ReadResults(ctx, id, "")
			finished <- outcome{entries: entries, err: err}
		}()
		awaitBlockedRead(t, commands, id)

		require.NoError(t, repository.AppendResult(ctx, id, "task-1", []byte("new result")))

		select {
		case got := <-finished:
			require.NoError(t, got.err)
			require.Len(t, got.entries, 1)
			assert.Equal(t, []byte("new result"), got.entries[0].Payload)
			assert.NotEmpty(t, got.entries[0].Cursor)
		case <-ctx.Done():
			t.Fatal("read did not return after publication", ctx.Err())
		}
	})

	t.Run("cancels_blocked_read_before_future_deadline", func(t *testing.T) {
		t.Parallel()

		repository, commands, id := newTestRepository(t)
		ctx, cancel := context.WithTimeout(t.Context(), redisTestTimeout)
		t.Cleanup(cancel)
		require.NoError(t, repository.CreateSearch(ctx, id, map[string]string{"user_id": "owner"}, time.Now().Add(time.Hour)))
		finished := make(chan error, 1)
		go func() {
			_, err := repository.ReadResults(ctx, id, "")
			finished <- err
		}()
		awaitBlockedRead(t, commands, id)

		cancel()

		select {
		case err := <-finished:
			assert.ErrorIs(t, err, context.Canceled)
		case <-time.After(time.Second):
			t.Fatal("blocked read did not return promptly after cancellation")
		}
	})
}
