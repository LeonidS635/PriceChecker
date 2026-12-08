package grpc

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	apimocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/api/grpc"
	grpcmocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/grpc"
	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
)

func TestHandler_WatchSearch(t *testing.T) {
	t.Parallel()

	t.Run("calls_workflow_and_releases_slot", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name        string
			after       *domain.ResultPosition
			workflowErr error
			wantCode    codes.Code
		}{
			{
				name: "replays_from_start",
			},
			{
				name:  "resumes_from_cursor",
				after: &domain.ResultPosition{Cursor: "1700000000000-1", Offset: 2},
			},
			{
				name:        "maps_workflow_error",
				workflowErr: fmt.Errorf("watch: %w", apperror.ErrSearchNotFound),
				wantCode:    codes.NotFound,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx      = userContext(t.Context())
					watcher  = apimocks.NewSearchWatcher(t)
					stream   = grpcmocks.NewServerStreamingServer[pb.WatchSearchResponse](t)
					h        = newTestHandler(t, nil, nil, watcher)
					req      = &pb.WatchSearchRequest{SearchId: testSearchID}
					watchCtx context.Context
				)
				if tc.after != nil {
					cursor, err := h.encodeCursor(uuid.MustParse(testSearchID), *tc.after)
					require.NoError(t, err)
					req.AfterCursor = &cursor
				}
				stream.EXPECT().Context().Return(ctx).Twice()
				watcher.EXPECT().WatchSearch(mock.Anything, workflow.WatchSearchInput{
					UserID:   uuid.MustParse(testUserID),
					SearchID: uuid.MustParse(testSearchID),
					After:    tc.after,
				}, &searchStream{stream: stream, handler: h}).
					RunAndReturn(func(ctx context.Context, _ workflow.WatchSearchInput, _ workflow.SearchStream) error {
						watchCtx = ctx
						return tc.workflowErr
					}).Twice()

				// With one slot, a second call succeeds only if the first released it.
				for range 2 {
					err := h.WatchSearch(req, stream)

					require.Equal(t, tc.wantCode, status.Code(err))
					require.NotNil(t, watchCtx)
					assert.ErrorIs(t, watchCtx.Err(), context.Canceled)
					md, ok := metadata.FromIncomingContext(watchCtx)
					require.True(t, ok)
					assert.Equal(t, []string{testUserID}, md.Get("user-id"))
				}
			})
		}
	})

	t.Run("rejects_invalid_request", func(t *testing.T) {
		t.Parallel()

		emptyCursor := ""
		testCases := []struct {
			name        string
			searchID    string
			afterCursor *string
		}{
			{
				name: "missing_search_id",
			},
			{
				name:     "malformed_search_id",
				searchID: "invalid",
			},
			{
				name:     "zero_search_id",
				searchID: uuid.Nil.String(),
			},
			{
				name:        "explicit_empty_cursor",
				searchID:    testSearchID,
				afterCursor: &emptyCursor,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					watcher = apimocks.NewSearchWatcher(t)
					stream  = grpcmocks.NewServerStreamingServer[pb.WatchSearchResponse](t)
					h       = newTestHandler(t, nil, nil, watcher)
				)
				stream.EXPECT().Context().Return(userContext(t.Context())).Once()

				err := h.WatchSearch(&pb.WatchSearchRequest{
					SearchId:    tc.searchID,
					AfterCursor: tc.afterCursor,
				}, stream)

				assert.Equal(t, codes.InvalidArgument, status.Code(err))
			})
		}
	})

	t.Run("rejects_unauthenticated_request", func(t *testing.T) {
		t.Parallel()

		var (
			watcher = apimocks.NewSearchWatcher(t)
			stream  = grpcmocks.NewServerStreamingServer[pb.WatchSearchResponse](t)
			h       = newTestHandler(t, nil, nil, watcher)
		)
		stream.EXPECT().Context().Return(t.Context()).Once()

		err := h.WatchSearch(&pb.WatchSearchRequest{SearchId: testSearchID}, stream)

		assert.Equal(t, codes.Unauthenticated, status.Code(err))
	})

	t.Run("limits_active_subscriptions_and_propagates_cancellation", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name     string
			stop     func(*Handler, context.CancelFunc)
			wantCode codes.Code
		}{
			{
				name:     "client_cancellation",
				stop:     func(_ *Handler, cancel context.CancelFunc) { cancel() },
				wantCode: codes.Canceled,
			},
			{
				name:     "server_shutdown",
				stop:     func(h *Handler, _ context.CancelFunc) { h.StopWatches() },
				wantCode: codes.Unavailable,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					watcher  = apimocks.NewSearchWatcher(t)
					stream   = grpcmocks.NewServerStreamingServer[pb.WatchSearchResponse](t)
					h        = newTestHandler(t, nil, nil, watcher)
					req      = &pb.WatchSearchRequest{SearchId: testSearchID}
					started  = make(chan struct{})
					returned = make(chan error, 1)
				)
				ctx, cancel := context.WithCancel(userContext(t.Context()))
				t.Cleanup(cancel)
				stream.EXPECT().Context().Return(ctx).Twice()
				watcher.EXPECT().WatchSearch(mock.Anything, workflow.WatchSearchInput{
					UserID:   uuid.MustParse(testUserID),
					SearchID: uuid.MustParse(testSearchID),
				}, &searchStream{stream: stream, handler: h}).
					RunAndReturn(func(ctx context.Context, _ workflow.WatchSearchInput, _ workflow.SearchStream) error {
						close(started)
						<-ctx.Done()
						return fmt.Errorf("watch: %w", ctx.Err())
					}).Once()

				go func() { returned <- h.WatchSearch(req, stream) }()
				select {
				case <-started:
				case <-time.After(5 * time.Second):
					t.Fatal("workflow did not start")
				}

				err := h.WatchSearch(req, stream)

				assert.Equal(t, codes.ResourceExhausted, status.Code(err))

				tc.stop(h, cancel)

				select {
				case err := <-returned:
					assert.Equal(t, tc.wantCode, status.Code(err))
				case <-time.After(5 * time.Second):
					t.Fatal("WatchSearch did not return on cancellation")
				}
			})
		}
	})

	t.Run("preserves_other_errors_during_shutdown", func(t *testing.T) {
		t.Parallel()

		var (
			watcher = apimocks.NewSearchWatcher(t)
			stream  = grpcmocks.NewServerStreamingServer[pb.WatchSearchResponse](t)
			h       = newTestHandler(t, nil, nil, watcher)
		)
		stream.EXPECT().Context().Return(userContext(t.Context())).Once()
		watcher.EXPECT().WatchSearch(mock.Anything, workflow.WatchSearchInput{
			UserID:   uuid.MustParse(testUserID),
			SearchID: uuid.MustParse(testSearchID),
		}, &searchStream{stream: stream, handler: h}).
			RunAndReturn(func(context.Context, workflow.WatchSearchInput, workflow.SearchStream) error {
				h.StopWatches()
				return apperror.ErrSearchNotFound
			}).Once()

		err := h.WatchSearch(&pb.WatchSearchRequest{SearchId: testSearchID}, stream)

		assert.Equal(t, codes.NotFound, status.Code(err))
	})
}
