package grpc

import (
	"context"
	"io"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	testUserID   = "10000000-0000-0000-0000-000000000001"
	testSearchID = "20000000-0000-0000-0000-000000000001"
	testTaskID   = "30000000-0000-0000-0000-000000000001"
)

func newTestHandler(t *testing.T, starter SearchStarter, getter SearchGetter, watcher SearchWatcher) *Handler {
	t.Helper()

	h := New(starter, getter, watcher, Config{
		MaxWatchSlots:    1,
		CursorSigningKey: []byte("test-cursor-signing-key"),
	}, slog.New(slog.NewTextHandler(io.Discard, nil)))
	t.Cleanup(h.StopWatches)

	return h
}

func userContext(ctx context.Context) context.Context {
	return metadata.NewIncomingContext(ctx, metadata.Pairs("user-id", testUserID))
}

func TestGetUserIDFromContext(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name string
		md   metadata.MD
		want uuid.UUID
	}{
		{
			name: "rejects_missing_metadata",
		},
		{
			name: "rejects_missing_user_id",
			md:   metadata.MD{},
		},
		{
			name: "rejects_multiple_user_ids",
			md:   metadata.Pairs("user-id", testUserID, "user-id", testUserID),
		},
		{
			name: "rejects_malformed_user_id",
			md:   metadata.Pairs("user-id", "invalid"),
		},
		{
			name: "rejects_zero_user_id",
			md:   metadata.Pairs("user-id", uuid.Nil.String()),
		},
		{
			name: "returns_user_id",
			md:   metadata.Pairs("user-id", testUserID),
			want: uuid.MustParse(testUserID),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			ctx := t.Context()
			if tc.md != nil {
				ctx = metadata.NewIncomingContext(ctx, tc.md)
			}

			got, err := getUserIDFromContext(ctx)

			if tc.want == uuid.Nil {
				assert.Equal(t, codes.Unauthenticated, status.Code(err))
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tc.want, got)
		})
	}
}
