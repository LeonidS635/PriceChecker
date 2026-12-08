//go:build integration

package redis_test

import (
	"context"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/redis/rueidis"
	"github.com/redis/rueidis/rueidiscompat"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage/redis"
)

const redisTestTimeout = 5 * time.Second

func redisTestURL(t *testing.T) string {
	t.Helper()

	value := os.Getenv("ORCHESTRATOR_REDIS_TEST_URL")
	require.NotEmpty(t, value, "set ORCHESTRATOR_REDIS_TEST_URL for integration tests")
	return value
}

func newTestRepository(t *testing.T) (*redis.Repository, rueidiscompat.Cmdable, string) {
	t.Helper()

	var (
		id         = uuid.NewString()
		clientName = "storage-test-" + id
	)
	u, err := url.Parse(redisTestURL(t))
	require.NoError(t, err)
	query := u.Query()
	query.Set("client_name", clientName)
	u.RawQuery = query.Encode()

	ctx, cancel := context.WithTimeout(t.Context(), redisTestTimeout)
	defer cancel()
	repository, err := redis.New(ctx, redis.Config{URL: u.String(), BlockingPoolSize: 1})
	require.NoError(t, err)
	t.Cleanup(repository.Close)

	options, err := rueidis.ParseURL(redisTestURL(t))
	require.NoError(t, err)
	options.Dialer.Timeout = redisTestTimeout
	client, err := rueidis.NewClient(options)
	require.NoError(t, err)
	t.Cleanup(client.Close)
	commands := rueidiscompat.NewAdapter(client)

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), redisTestTimeout)
		defer cleanupCancel()
		assert.NoError(t, commands.Del(cleanupCtx, searchKeys(id)...).Err())
	})

	return repository, commands, id
}

func searchKeys(id string) []string {
	return []string{
		"search:{" + id + "}:meta",
		"search:{" + id + "}:results",
		"search:{" + id + "}:result_index",
	}
}

func assertExpiration(t *testing.T, commands rueidiscompat.Cmdable, id string, deadline time.Time) {
	t.Helper()

	for _, key := range searchKeys(id) {
		expiresAt, err := commands.PExpireTime(t.Context(), key).Result()
		require.NoError(t, err)
		assert.Equal(t, time.Duration(deadline.UnixMilli())*time.Millisecond, expiresAt, key)
	}
}

func awaitBlockedRead(t *testing.T, commands rueidiscompat.Cmdable, id string) {
	t.Helper()

	// Observe XREAD on the server before publishing or cancelling; a started goroutine alone is insufficient.
	require.EventuallyWithT(t, func(collect *assert.CollectT) {
		clients, err := commands.ClientList(t.Context()).Result()
		if !assert.NoError(collect, err) {
			return
		}
		for _, client := range strings.Split(clients, "\n") {
			if !strings.Contains(client, "name=storage-test-"+id+" ") || !strings.Contains(client, "cmd=xread ") {
				continue
			}
			for _, field := range strings.Fields(client) {
				if flags, ok := strings.CutPrefix(field, "flags="); ok && strings.Contains(flags, "b") {
					return
				}
			}
		}
		assert.Fail(collect, "XREAD is not blocked yet")
	}, redisTestTimeout, 10*time.Millisecond)
}
