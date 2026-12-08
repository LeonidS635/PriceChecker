package workflow_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	workflowmocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/workflow"
)

func TestWatchSearch_WatchSearch(t *testing.T) {
	t.Parallel()

	var (
		search = newTestSearch()
		in     = workflow.WatchSearchInput{
			SearchID: search.ID,
			UserID:   search.UserID,
		}
		first = domain.ResultRecord{
			Position: domain.ResultPosition{
				Cursor: "1-0",
				Offset: 1,
			},
			Result: domain.Result{
				SearchID: search.ID,
				TaskID:   search.Tasks[0].ID,
				Offers: []domain.Offer{
					{PartNumber: "PN-1"},
				},
			},
		}
		second = domain.ResultRecord{
			Position: domain.ResultPosition{
				Cursor: "2-0",
				Offset: 2,
			},
			Result: domain.Result{
				SearchID: search.ID,
				TaskID:   search.Tasks[1].ID,
				Error: &domain.ResultError{
					Code:    "site_unavailable",
					Message: "Site is unavailable",
				},
			},
		}
	)

	t.Run("streaming", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name    string
			after   *domain.ResultPosition
			batches [][]domain.ResultRecord
		}{
			{
				name: "streams_full_batch_in_order",
				batches: [][]domain.ResultRecord{
					{first, second},
				},
			},
			{
				name: "advances_cursor_between_batches",
				batches: [][]domain.ResultRecord{
					{first},
					{second},
				},
			},
			{
				name:  "resumes_after_supplied_position",
				after: &first.Position,
				batches: [][]domain.ResultRecord{
					{second},
				},
			},
			{
				name:  "finishes_without_reading_when_cursor_is_complete",
				after: &second.Position,
			},
			{
				name: "keeps_position_after_empty_batch",
				batches: [][]domain.ResultRecord{
					nil,
					{first, second},
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx    = context.WithValue(t.Context(), requestIDKey{}, "request-1")
					uc     = workflowmocks.NewWatchSearchUseCase(t)
					stream = workflowmocks.NewSearchStream(t)
					w      = workflow.NewWatchSearch(uc)
					input  = workflow.WatchSearchInput{
						SearchID: in.SearchID,
						UserID:   in.UserID,
						After:    tc.after,
					}
					requestContext = mock.MatchedBy(func(ctx context.Context) bool {
						return ctx.Value(requestIDKey{}) == "request-1"
					})
					operationContexts []context.Context
					sendCalls         []*mock.Call
				)

				uc.EXPECT().
					GetSearch(ctx, input.SearchID, &input.UserID).
					Return(search, nil).
					Once()

				position := tc.after
				for _, batch := range tc.batches {
					uc.EXPECT().
						ReadResults(requestContext, search, position).
						Run(func(ctx context.Context, _ domain.Search, _ *domain.ResultPosition) {
							operationContexts = append(operationContexts, ctx)
						}).
						Return(batch, nil).
						Once()

					for _, record := range batch {
						call := stream.EXPECT().
							SendResult(requestContext, record).
							Run(func(ctx context.Context, _ domain.ResultRecord) {
								operationContexts = append(operationContexts, ctx)
							}).
							Return(nil).
							Once()
						sendCalls = append(sendCalls, call)
					}

					if len(batch) > 0 {
						position = &batch[len(batch)-1].Position
					}
				}
				mock.InOrder(sendCalls...)

				err := w.WatchSearch(ctx, input, stream)

				require.NoError(t, err)

				assert.NoError(t, ctx.Err())
				for _, operationCtx := range operationContexts {
					deadline, ok := operationCtx.Deadline()
					require.True(t, ok)

					assert.Equal(t, search.Deadline, deadline)
					assert.ErrorIs(t, operationCtx.Err(), context.Canceled)
				}
			})
		}
	})

	t.Run("dependency_error", func(t *testing.T) {
		t.Parallel()

		var (
			readErr = errors.New("read results failed")
			sendErr = errors.New("send result failed")
		)
		testCases := []struct {
			name       string
			setupMocks func(context.Context, *workflowmocks.WatchSearchUseCase, *workflowmocks.SearchStream)
			wantErr    error
		}{
			{
				name: "stops_when_search_cannot_be_accessed",
				setupMocks: func(ctx context.Context, uc *workflowmocks.WatchSearchUseCase, _ *workflowmocks.SearchStream) {
					uc.EXPECT().
						GetSearch(ctx, in.SearchID, &in.UserID).
						Return(domain.Search{}, apperror.ErrSearchOwnerMismatch).
						Once()
				},
				wantErr: apperror.ErrSearchOwnerMismatch,
			},
			{
				name: "stops_when_read_fails",
				setupMocks: func(ctx context.Context, uc *workflowmocks.WatchSearchUseCase, _ *workflowmocks.SearchStream) {
					uc.EXPECT().GetSearch(ctx, in.SearchID, &in.UserID).Return(search, nil).Once()
					uc.EXPECT().
						ReadResults(mock.Anything, search, (*domain.ResultPosition)(nil)).
						Return(nil, readErr).
						Once()
				},
				wantErr: readErr,
			},
			{
				name: "stops_without_sending_remaining_results_when_send_fails",
				setupMocks: func(ctx context.Context, uc *workflowmocks.WatchSearchUseCase, stream *workflowmocks.SearchStream) {
					uc.EXPECT().GetSearch(ctx, in.SearchID, &in.UserID).Return(search, nil).Once()
					uc.EXPECT().
						ReadResults(mock.Anything, search, (*domain.ResultPosition)(nil)).
						Return([]domain.ResultRecord{first, second}, nil).
						Once()
					stream.EXPECT().SendResult(mock.Anything, first).Return(sendErr).Once()
				},
				wantErr: sendErr,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx    = t.Context()
					uc     = workflowmocks.NewWatchSearchUseCase(t)
					stream = workflowmocks.NewSearchStream(t)
					w      = workflow.NewWatchSearch(uc)
				)

				tc.setupMocks(ctx, uc, stream)

				err := w.WatchSearch(ctx, in, stream)

				assert.ErrorIs(t, err, tc.wantErr)
			})
		}
	})

	t.Run("expired_search", func(t *testing.T) {
		t.Parallel()

		var (
			ctx           = t.Context()
			uc            = workflowmocks.NewWatchSearchUseCase(t)
			stream        = workflowmocks.NewSearchStream(t)
			w             = workflow.NewWatchSearch(uc)
			expiredSearch = newTestSearch()
		)
		expiredSearch.Deadline = time.Unix(1, 0)

		uc.EXPECT().GetSearch(ctx, in.SearchID, &in.UserID).Return(expiredSearch, nil).Once()
		uc.EXPECT().
			ReadResults(mock.MatchedBy(func(ctx context.Context) bool {
				return errors.Is(ctx.Err(), context.DeadlineExceeded)
			}), expiredSearch, (*domain.ResultPosition)(nil)).
			Return(nil, context.DeadlineExceeded).
			Once()

		err := w.WatchSearch(ctx, in, stream)

		assert.ErrorIs(t, err, context.DeadlineExceeded)
	})

	t.Run("request_cancelled_during_streaming", func(t *testing.T) {
		t.Parallel()

		ctx, cancel := context.WithCancel(t.Context())
		t.Cleanup(cancel)

		var (
			uc     = workflowmocks.NewWatchSearchUseCase(t)
			stream = workflowmocks.NewSearchStream(t)
			w      = workflow.NewWatchSearch(uc)
		)

		uc.EXPECT().GetSearch(ctx, in.SearchID, &in.UserID).Return(search, nil).Once()
		uc.EXPECT().
			ReadResults(mock.Anything, search, (*domain.ResultPosition)(nil)).
			Return([]domain.ResultRecord{first}, nil).
			Once()
		stream.EXPECT().
			SendResult(mock.Anything, first).
			Run(func(_ context.Context, _ domain.ResultRecord) {
				cancel()
			}).
			Return(nil).
			Once()
		uc.EXPECT().
			ReadResults(mock.MatchedBy(func(ctx context.Context) bool {
				return errors.Is(ctx.Err(), context.Canceled)
			}), search, &first.Position).
			Return(nil, context.Canceled).
			Once()

		err := w.WatchSearch(ctx, in, stream)

		assert.ErrorIs(t, err, context.Canceled)
	})
}
