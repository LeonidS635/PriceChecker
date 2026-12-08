package workflow_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	workflowmocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/workflow"
)

func TestSaveResult_SaveResult(t *testing.T) {
	t.Parallel()

	var (
		cfg = workflow.SaveResultConfig{SaveResultTimeout: time.Minute}
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	)

	t.Run("get_search_error", func(t *testing.T) {
		t.Parallel()

		lookupErr := errors.New("lookup failed")
		testCases := []struct {
			name    string
			getErr  error
			wantErr error
		}{
			{
				name:   "ignores_result_for_missing_search",
				getErr: fmt.Errorf("load search: %w", apperror.ErrSearchNotFound),
			},
			{
				name:    "propagates_lookup_failure",
				getErr:  lookupErr,
				wantErr: lookupErr,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					uc     = workflowmocks.NewSaveResultUseCase(t)
					w      = workflow.NewSaveResult(uc, cfg, log)
					search = newTestSearch()
					result = domain.Result{
						SearchID: search.ID,
						TaskID:   search.Tasks[0].ID,
					}
				)

				uc.EXPECT().
					GetSearch(mock.Anything, result.SearchID, (*uuid.UUID)(nil)).
					Return(domain.Search{}, tc.getErr).
					Once()

				err := w.SaveResult(t.Context(), result)

				if tc.wantErr != nil {
					assert.ErrorIs(t, err, tc.wantErr)

					return
				}

				assert.NoError(t, err)
			})
		}
	})

	t.Run("save_result", func(t *testing.T) {
		t.Parallel()

		storageErr := errors.New("storage unavailable")
		testCases := []struct {
			name    string
			saveErr error
			wantErr error
		}{
			{
				name: "saves_result_against_loaded_search",
			},
			{
				name:    "ignores_unrelated_task",
				saveErr: fmt.Errorf("validate result: %w", apperror.ErrIncorrectTask),
			},
			{
				name:    "propagates_save_failure",
				saveErr: storageErr,
				wantErr: storageErr,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx    = context.WithValue(t.Context(), requestIDKey{}, "request-1")
					uc     = workflowmocks.NewSaveResultUseCase(t)
					w      = workflow.NewSaveResult(uc, cfg, log)
					search = newTestSearch()
					result = domain.Result{
						SearchID: search.ID,
						TaskID:   search.Tasks[0].ID,
						Offers: []domain.Offer{
							{PartNumber: "PN-1"},
						},
					}
					requestContext = mock.MatchedBy(func(ctx context.Context) bool {
						return ctx.Value(requestIDKey{}) == "request-1"
					})
					operationContexts []context.Context
				)

				uc.EXPECT().
					GetSearch(requestContext, result.SearchID, (*uuid.UUID)(nil)).
					Run(func(ctx context.Context, _ uuid.UUID, _ *uuid.UUID) {
						operationContexts = append(operationContexts, ctx)
					}).
					Return(search, nil).
					Once()
				uc.EXPECT().
					SaveResult(requestContext, search, result).
					Run(func(ctx context.Context, _ domain.Search, _ domain.Result) {
						operationContexts = append(operationContexts, ctx)
					}).
					Return(tc.saveErr).
					Once()

				before := time.Now()
				err := w.SaveResult(ctx, result)
				after := time.Now()

				if tc.wantErr != nil {
					assert.ErrorIs(t, err, tc.wantErr)
				} else {
					assert.NoError(t, err)
				}

				assert.NoError(t, ctx.Err())
				for _, operationCtx := range operationContexts {
					deadline, ok := operationCtx.Deadline()
					require.True(t, ok)

					assert.WithinRange(t, deadline, before.Add(cfg.SaveResultTimeout), after.Add(cfg.SaveResultTimeout))
					assert.ErrorIs(t, operationCtx.Err(), context.Canceled)
				}
			})
		}
	})
}
