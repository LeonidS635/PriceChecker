package usecase_test

import (
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/usecase"
	usecasemocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/usecase"
)

func TestUseCase_SaveResult(t *testing.T) {
	t.Parallel()

	var (
		searchID = uuid.MustParse("20000000-0000-0000-0000-000000000001")
		taskID   = uuid.MustParse("30000000-0000-0000-0000-000000000002")
	)

	t.Run("valid_task", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name       string
			offers     []domain.Offer
			resultErr  *domain.ResultError
			storageErr error
		}{
			{
				name: "saves_offers",
				offers: []domain.Offer{
					{
						PartNumber: "PN-1",
						Price: &domain.Price{
							Dollars: 125,
							Cents:   50,
						},
					},
				},
			},
			{
				name: "saves_task_error",
				resultErr: &domain.ResultError{
					Code:    "site_unavailable",
					Message: "Site is unavailable",
				},
			},
			{
				name: "saves_empty_result",
			},
			{
				name:       "propagates_storage_error",
				storageErr: errors.New("storage unavailable"),
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx    = t.Context()
					store  = usecasemocks.NewStorage(t)
					uc     = usecase.New(store, usecase.Config{})
					search = domain.Search{
						ID: searchID,
						Tasks: []domain.Task{
							{ID: uuid.MustParse("30000000-0000-0000-0000-000000000001")},
							{ID: taskID},
						},
					}
					result = domain.Result{
						SearchID: search.ID,
						TaskID:   taskID,
						Offers:   tc.offers,
						Error:    tc.resultErr,
					}
				)

				store.EXPECT().
					AppendResult(ctx, result).
					Return(tc.storageErr).
					Once()

				err := uc.SaveResult(ctx, search, result)

				if tc.storageErr != nil {
					assert.ErrorIs(t, err, tc.storageErr)

					return
				}

				assert.NoError(t, err)
			})
		}
	})

	t.Run("incorrect_task", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name   string
			result domain.Result
		}{
			{
				name: "rejects_result_for_another_search",
				result: domain.Result{
					SearchID: uuid.MustParse("20000000-0000-0000-0000-000000000002"),
					TaskID:   taskID,
				},
			},
			{
				name: "rejects_task_not_in_search",
				result: domain.Result{
					SearchID: searchID,
					TaskID:   uuid.MustParse("30000000-0000-0000-0000-000000000003"),
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					store  = usecasemocks.NewStorage(t)
					uc     = usecase.New(store, usecase.Config{})
					search = domain.Search{
						ID: searchID,
						Tasks: []domain.Task{
							{ID: taskID},
						},
					}
				)

				err := uc.SaveResult(t.Context(), search, tc.result)

				assert.ErrorIs(t, err, apperror.ErrIncorrectTask)
			})
		}
	})
}

func TestUseCase_ReadResults(t *testing.T) {
	t.Parallel()

	var (
		searchID = uuid.MustParse("20000000-0000-0000-0000-000000000001")
		first    = domain.ResultRecord{
			Position: domain.ResultPosition{
				Cursor: "1796472000000-0",
				Offset: 1,
			},
			Result: domain.Result{
				SearchID: searchID,
				TaskID:   uuid.MustParse("30000000-0000-0000-0000-000000000001"),
				Offers: []domain.Offer{
					{
						PartNumber: "PN-1",
					},
				},
			},
		}
		second = domain.ResultRecord{
			Position: domain.ResultPosition{
				Cursor: "1796472000000-1",
				Offset: 2,
			},
			Result: domain.Result{
				SearchID: searchID,
				TaskID:   uuid.MustParse("30000000-0000-0000-0000-000000000002"),
				Error: &domain.ResultError{
					Code:    "site_unavailable",
					Message: "Site is unavailable",
				},
			},
		}
	)
	testCases := []struct {
		name       string
		after      *domain.ResultPosition
		want       []domain.ResultRecord
		storageErr error
	}{
		{
			name: "reads_from_beginning",
			want: []domain.ResultRecord{first, second},
		},
		{
			name:  "reads_after_position",
			after: &first.Position,
			want:  []domain.ResultRecord{second},
		},
		{
			name:  "returns_empty_batch",
			after: &second.Position,
			want:  []domain.ResultRecord{},
		},
		{
			name:       "propagates_storage_error",
			storageErr: errors.New("storage unavailable"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				ctx    = t.Context()
				store  = usecasemocks.NewStorage(t)
				uc     = usecase.New(store, usecase.Config{})
				search = domain.Search{ID: searchID}
			)

			store.EXPECT().
				ReadResults(ctx, search.ID, tc.after).
				Return(tc.want, tc.storageErr).
				Once()

			got, err := uc.ReadResults(ctx, search, tc.after)

			if tc.storageErr != nil {
				assert.ErrorIs(t, err, tc.storageErr)
				assert.Nil(t, got)

				return
			}

			require.NoError(t, err)

			assert.Equal(t, tc.want, got)
		})
	}
}
