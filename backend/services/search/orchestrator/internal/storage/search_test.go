package storage_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage"
	storagemocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/storage"
)

func TestStore_CreateSearch(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		tasks         []domain.Task
		wantTasks     string
		repositoryErr error
	}{
		{
			name:      "encodes_search_fields",
			tasks:     newTestSearch().Tasks,
			wantTasks: tasksJSON,
		},
		{
			name:      "encodes_no_tasks_as_empty_array",
			wantTasks: "[]",
		},
		{
			name:          "propagates_repository_error",
			tasks:         newTestSearch().Tasks,
			wantTasks:     tasksJSON,
			repositoryErr: errors.New("create failed"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				ctx          = context.WithValue(t.Context(), requestIDKey{}, "create")
				repository   = storagemocks.NewRepository(t)
				store        = storage.New(repository, storage.Config{OperationTimeout: operationTimeout})
				search       = newTestSearch()
				fields       = searchFields()
				operationCtx context.Context
			)
			search.Tasks = tc.tasks
			fields["tasks"] = tc.wantTasks

			repository.EXPECT().
				CreateSearch(mock.Anything, searchID, fields, search.Deadline).
				Run(func(ctx context.Context, _ string, _ map[string]string, _ time.Time) {
					operationCtx = ctx
				}).
				Return(tc.repositoryErr).
				Once()

			before := time.Now()
			err := store.CreateSearch(ctx, search)
			after := time.Now()

			if tc.repositoryErr != nil {
				assert.ErrorIs(t, err, tc.repositoryErr)
			} else {
				assert.NoError(t, err)
			}

			assertOperationContext(t, operationCtx, ctx, before, after)
		})
	}
}

func TestStore_GetSearch(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name      string
			tasksJSON string
			wantTasks []domain.Task
		}{
			{
				name:      "decodes_search_fields",
				tasksJSON: tasksJSON,
				wantTasks: newTestSearch().Tasks,
			},
			{
				name:      "decodes_empty_tasks",
				tasksJSON: "[]",
				wantTasks: []domain.Task{},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx          = context.WithValue(t.Context(), requestIDKey{}, "get")
					repository   = storagemocks.NewRepository(t)
					store        = storage.New(repository, storage.Config{OperationTimeout: operationTimeout})
					fields       = searchFields()
					want         = newTestSearch()
					operationCtx context.Context
				)
				fields["tasks"] = tc.tasksJSON
				want.Tasks = tc.wantTasks

				repository.EXPECT().
					GetSearch(mock.Anything, searchID).
					Run(func(ctx context.Context, _ string) {
						operationCtx = ctx
					}).
					Return(fields, nil).
					Once()

				before := time.Now()
				got, err := store.GetSearch(ctx, want.ID)
				after := time.Now()

				require.NoError(t, err)

				assert.Equal(t, want, got)
				assertOperationContext(t, operationCtx, ctx, before, after)
			})
		}
	})

	t.Run("lookup_error", func(t *testing.T) {
		t.Parallel()

		lookupErr := errors.New("lookup failed")
		testCases := []struct {
			name          string
			fields        map[string]string
			repositoryErr error
			wantErr       error
		}{
			{
				name:    "rejects_missing_search",
				fields:  map[string]string{},
				wantErr: apperror.ErrSearchNotFound,
			},
			{
				name:          "propagates_repository_error",
				repositoryErr: lookupErr,
				wantErr:       lookupErr,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					repository = storagemocks.NewRepository(t)
					store      = storage.New(repository, storage.Config{OperationTimeout: operationTimeout})
				)
				repository.EXPECT().GetSearch(mock.Anything, searchID).Return(tc.fields, tc.repositoryErr).Once()

				got, err := store.GetSearch(t.Context(), uuid.MustParse(searchID))

				assert.ErrorIs(t, err, tc.wantErr)
				assert.Empty(t, got)
			})
		}
	})

	t.Run("invalid_metadata", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name  string
			field string
			value string
		}{
			{
				name:  "invalid_owner",
				field: "user_id",
				value: "not-a-uuid",
			},
			{
				name:  "invalid_deadline",
				field: "deadline",
				value: "not-a-number",
			},
			{
				name:  "invalid_tasks_json",
				field: "tasks",
				value: "[",
			},
			{
				name:  "invalid_task_id",
				field: "tasks",
				value: `[{"task_id":"invalid"}]`,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					repository = storagemocks.NewRepository(t)
					store      = storage.New(repository, storage.Config{OperationTimeout: operationTimeout})
					fields     = searchFields()
				)
				fields[tc.field] = tc.value
				repository.EXPECT().GetSearch(mock.Anything, searchID).Return(fields, nil).Once()

				got, err := store.GetSearch(t.Context(), uuid.MustParse(searchID))

				assert.ErrorContains(t, err, tc.field)
				assert.NotErrorIs(t, err, apperror.ErrSearchNotFound)
				assert.Empty(t, got)
			})
		}
	})
}
