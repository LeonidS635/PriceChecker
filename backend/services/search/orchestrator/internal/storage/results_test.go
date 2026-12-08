package storage_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage"
	storagemocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/storage"
)

func TestStore_AppendResult(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name          string
		offers        []domain.Offer
		resultErr     *domain.ResultError
		wantJSON      string
		repositoryErr error
	}{
		{
			name: "encodes_all_offer_fields_and_preserves_optional_zero_values",
			offers: []domain.Offer{
				fullOffer(),
				{PartNumber: "PN-2"},
				{PartNumber: "PN-3", Price: &domain.Price{}},
			},
			wantJSON: fmt.Sprintf(`{"task_id":%q,"offers":%s}`, taskID, offersJSON),
		},
		{
			name:      "encodes_task_error",
			resultErr: &domain.ResultError{Code: "unavailable", Message: "Site unavailable"},
			wantJSON:  fmt.Sprintf(`{"task_id":%q,"offers":[],"error":{"code":"unavailable","message":"Site unavailable"}}`, taskID),
		},
		{
			name:     "encodes_nil_offers_as_empty_array",
			wantJSON: fmt.Sprintf(`{"task_id":%q,"offers":[]}`, taskID),
		},
		{
			name:          "propagates_repository_error",
			wantJSON:      fmt.Sprintf(`{"task_id":%q,"offers":[]}`, taskID),
			repositoryErr: errors.New("append failed"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				ctx        = context.WithValue(t.Context(), requestIDKey{}, "append")
				repository = storagemocks.NewRepository(t)
				store      = storage.New(repository, storage.Config{OperationTimeout: operationTimeout})
				result     = domain.Result{
					SearchID: uuid.MustParse(searchID),
					TaskID:   uuid.MustParse(taskID),
					Offers:   tc.offers,
					Error:    tc.resultErr,
				}
				operationCtx context.Context
				payload      []byte
			)

			repository.EXPECT().
				AppendResult(mock.Anything, searchID, taskID, mock.MatchedBy(json.Valid)).
				Run(func(ctx context.Context, _, _ string, data []byte) {
					operationCtx = ctx
					payload = data
				}).
				Return(tc.repositoryErr).
				Once()

			before := time.Now()
			err := store.AppendResult(ctx, result)
			after := time.Now()

			if tc.repositoryErr != nil {
				assert.ErrorIs(t, err, tc.repositoryErr)
			} else {
				assert.NoError(t, err)
			}

			assert.JSONEq(t, tc.wantJSON, string(payload))
			assertOperationContext(t, operationCtx, ctx, before, after)
		})
	}
}

func TestStore_ReadResults(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name       string
			after      *domain.ResultPosition
			wantCursor string
			wantOffset uint64
		}{
			{
				name:       "starts_from_beginning",
				wantOffset: 1,
			},
			{
				name:       "continues_from_supplied_cursor_and_offset",
				after:      &domain.ResultPosition{Cursor: "5-0", Offset: 5},
				wantCursor: "5-0",
				wantOffset: 6,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx        = t.Context()
					repository = storagemocks.NewRepository(t)
					store      = storage.New(repository, storage.Config{OperationTimeout: -time.Second})
					id         = uuid.MustParse(searchID)
					entries    = []storage.ResultEntry{
						{
							Cursor:  "10-0",
							Payload: []byte(fmt.Sprintf(`{"task_id":%q,"offers":%s}`, taskID, offersJSON)),
						},
						{
							Cursor:  "11-0",
							Payload: []byte(`{"task_id":"30000000-0000-0000-0000-000000000002","offers":null,"error":{"code":"unavailable","message":"Site unavailable"}}`),
						},
					}
					want = []domain.ResultRecord{
						{
							Position: domain.ResultPosition{Cursor: "10-0", Offset: tc.wantOffset},
							Result: domain.Result{
								SearchID: id,
								TaskID:   uuid.MustParse(taskID),
								Offers: []domain.Offer{
									fullOffer(),
									{PartNumber: "PN-2"},
									{PartNumber: "PN-3", Price: &domain.Price{}},
								},
							},
						},
						{
							Position: domain.ResultPosition{Cursor: "11-0", Offset: tc.wantOffset + 1},
							Result: domain.Result{
								SearchID: id,
								TaskID:   uuid.MustParse("30000000-0000-0000-0000-000000000002"),
								Offers:   []domain.Offer{},
								Error:    &domain.ResultError{Code: "unavailable", Message: "Site unavailable"},
							},
						},
					}
				)

				// Blocking reads must receive the caller's context, even with an expired operation timeout.
				repository.EXPECT().ReadResults(ctx, searchID, tc.wantCursor).Return(entries, nil).Once()

				got, err := store.ReadResults(ctx, id, tc.after)

				require.NoError(t, err)

				assert.Equal(t, want, got)
				if tc.after != nil {
					assert.Equal(t, domain.ResultPosition{Cursor: "5-0", Offset: 5}, *tc.after)
				}
			})
		}
	})

	t.Run("empty_batch", func(t *testing.T) {
		t.Parallel()

		var (
			ctx        = t.Context()
			repository = storagemocks.NewRepository(t)
			store      = storage.New(repository, storage.Config{})
		)
		repository.EXPECT().ReadResults(ctx, searchID, "").Return(nil, nil).Once()

		got, err := store.ReadResults(ctx, uuid.MustParse(searchID), nil)

		require.NoError(t, err)

		assert.Empty(t, got)
	})

	t.Run("repository_error", func(t *testing.T) {
		t.Parallel()

		var (
			ctx        = t.Context()
			repository = storagemocks.NewRepository(t)
			store      = storage.New(repository, storage.Config{})
			wantErr    = errors.New("read failed")
		)
		repository.EXPECT().ReadResults(ctx, searchID, "").Return(nil, wantErr).Once()

		got, err := store.ReadResults(ctx, uuid.MustParse(searchID), nil)

		assert.ErrorIs(t, err, wantErr)
		assert.Nil(t, got)
	})

	t.Run("corrupt_payload", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name    string
			payload string
		}{
			{
				name:    "invalid_json",
				payload: "{",
			},
			{
				name:    "invalid_task_id",
				payload: `{"task_id":"invalid"}`,
			},
			{
				name:    "invalid_offer_field_type",
				payload: `{"offers":[{"qty":"many"}]}`,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx        = t.Context()
					repository = storagemocks.NewRepository(t)
					store      = storage.New(repository, storage.Config{})
					entries    = []storage.ResultEntry{
						{
							Cursor:  "10-0",
							Payload: []byte(fmt.Sprintf(`{"task_id":%q,"offers":[]}`, taskID)),
						},
						{
							Cursor:  "11-0",
							Payload: []byte(tc.payload),
						},
					}
				)
				repository.EXPECT().ReadResults(ctx, searchID, "").Return(entries, nil).Once()

				got, err := store.ReadResults(ctx, uuid.MustParse(searchID), nil)

				assert.ErrorContains(t, err, "11-0")
				assert.Nil(t, got)
			})
		}
	})
}
