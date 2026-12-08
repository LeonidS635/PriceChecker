package workflow_test

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/usecase"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	workflowmocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/workflow"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func TestStartSearch_StartSearch(t *testing.T) {
	t.Parallel()

	var (
		cfg = workflow.StartSearchConfig{StartSearchTimeout: time.Minute}
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	)

	t.Run("publishes_all_tasks", func(t *testing.T) {
		t.Parallel()

		var (
			ctx       = context.WithValue(t.Context(), requestIDKey{}, "request-1")
			uc        = workflowmocks.NewStartSearchUseCase(t)
			publisher = workflowmocks.NewTaskPublisher(t)
			w         = workflow.NewStartSearch(uc, publisher, cfg, log)
			search    = newTestSearch()
			in        = workflow.StartSearchInput{
				UserID:      search.UserID,
				PartNumbers: []string{"PN-1"},
				SiteIDs:     []sites.ID{sites.Aerobay, sites.SatAir},
			}
			requestContext = mock.MatchedBy(func(ctx context.Context) bool {
				return ctx.Value(requestIDKey{}) == "request-1"
			})
			operationContexts []context.Context
		)

		uc.EXPECT().
			CreateSearch(requestContext, usecase.CreateSearchInput{
				UserID:      in.UserID,
				PartNumbers: in.PartNumbers,
				SiteIDs:     in.SiteIDs,
			}).
			Run(func(ctx context.Context, _ usecase.CreateSearchInput) {
				operationContexts = append(operationContexts, ctx)
			}).
			Return(search, nil).
			Once()

		for _, task := range search.Tasks {
			publisher.EXPECT().
				PublishTask(requestContext, search.ID, search.UserID, task).
				Run(func(ctx context.Context, _, _ uuid.UUID, _ domain.Task) {
					operationContexts = append(operationContexts, ctx)
				}).
				Return(nil).
				Once()
		}

		before := time.Now()
		got, err := w.StartSearch(ctx, in)
		after := time.Now()

		require.NoError(t, err)

		assert.Equal(t, search, got)
		assert.NoError(t, ctx.Err())
		for _, operationCtx := range operationContexts {
			deadline, ok := operationCtx.Deadline()
			require.True(t, ok)

			assert.WithinRange(t, deadline, before.Add(cfg.StartSearchTimeout), after.Add(cfg.StartSearchTimeout))
			assert.ErrorIs(t, operationCtx.Err(), context.Canceled)
		}
	})

	t.Run("create_error", func(t *testing.T) {
		t.Parallel()

		var (
			uc        = workflowmocks.NewStartSearchUseCase(t)
			publisher = workflowmocks.NewTaskPublisher(t)
			w         = workflow.NewStartSearch(uc, publisher, cfg, log)
			in        = workflow.StartSearchInput{}
			wantErr   = errors.New("create search failed")
		)

		uc.EXPECT().
			CreateSearch(mock.Anything, usecase.CreateSearchInput{}).
			Return(domain.Search{}, wantErr).
			Once()

		got, err := w.StartSearch(t.Context(), in)

		assert.ErrorIs(t, err, wantErr)
		assert.Empty(t, got)
	})

	t.Run("publication_failure", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name    string
			saveErr error
		}{
			{
				name: "continues_after_saving_failure",
			},
			{
				name:    "stops_when_failure_cannot_be_saved",
				saveErr: errors.New("save result failed"),
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					uc        = workflowmocks.NewStartSearchUseCase(t)
					publisher = workflowmocks.NewTaskPublisher(t)
					w         = workflow.NewStartSearch(uc, publisher, cfg, log)
					search    = newTestSearch()
					in        = workflow.StartSearchInput{
						UserID:      search.UserID,
						PartNumbers: []string{"PN-1"},
						SiteIDs:     []sites.ID{sites.Aerobay, sites.SatAir},
					}
					failedResult = domain.Result{
						SearchID: search.ID,
						TaskID:   search.Tasks[0].ID,
						Error: &domain.ResultError{
							Code:    "publish_failed",
							Message: "Could not submit the task for execution",
						},
					}
				)

				uc.EXPECT().
					CreateSearch(mock.Anything, usecase.CreateSearchInput{
						UserID:      in.UserID,
						PartNumbers: in.PartNumbers,
						SiteIDs:     in.SiteIDs,
					}).
					Return(search, nil).
					Once()
				publisher.EXPECT().
					PublishTask(mock.Anything, search.ID, search.UserID, search.Tasks[0]).
					Return(errors.New("broker unavailable")).
					Once()
				uc.EXPECT().
					SaveResult(mock.Anything, search, failedResult).
					Return(tc.saveErr).
					Once()

				if tc.saveErr == nil {
					publisher.EXPECT().
						PublishTask(mock.Anything, search.ID, search.UserID, search.Tasks[1]).
						Return(nil).
						Once()
				}

				got, err := w.StartSearch(t.Context(), in)

				if tc.saveErr != nil {
					assert.ErrorIs(t, err, tc.saveErr)
					assert.Empty(t, got)

					return
				}

				require.NoError(t, err)

				assert.Equal(t, search, got)
			})
		}
	})
}
