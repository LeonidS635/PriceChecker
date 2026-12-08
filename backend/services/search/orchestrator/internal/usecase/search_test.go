package usecase_test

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
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/usecase"
	usecasemocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/usecase"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func TestUseCase_CreateSearch(t *testing.T) {
	t.Parallel()

	var (
		userID = uuid.MustParse("10000000-0000-0000-0000-000000000001")
		cfg    = usecase.Config{
			MaxParts:         2,
			MaxPartNumberLen: 4,
			EnabledSites:     []sites.ID{sites.Aerobay, sites.SatAir},
			SearchLifetime:   time.Hour,
		}
	)

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name        string
			partNumbers []string
			siteIDs     []sites.ID
			wantTasks   []domain.Task
		}{
			{
				name:        "creates_tasks_at_input_limits",
				partNumbers: []string{"PN-1", "PN-2"},
				siteIDs:     []sites.ID{sites.Aerobay, sites.SatAir},
				wantTasks: []domain.Task{
					{PartNumber: "PN-1", SiteID: sites.Aerobay},
					{PartNumber: "PN-1", SiteID: sites.SatAir},
					{PartNumber: "PN-2", SiteID: sites.Aerobay},
					{PartNumber: "PN-2", SiteID: sites.SatAir},
				},
			},
			{
				name:        "normalizes_before_validating_limits",
				partNumbers: []string{"  pN-1 ", "", "\t", "PN-1", " pn-2  ", "PN-2"},
				siteIDs:     []sites.ID{sites.SatAir, sites.SatAir, sites.Aerobay},
				wantTasks: []domain.Task{
					{PartNumber: "pN-1", SiteID: sites.SatAir},
					{PartNumber: "pN-1", SiteID: sites.Aerobay},
					{PartNumber: "pn-2", SiteID: sites.SatAir},
					{PartNumber: "pn-2", SiteID: sites.Aerobay},
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx   = t.Context()
					store = usecasemocks.NewStorage(t)
					uc    = usecase.New(store, cfg)
					in    = usecase.CreateSearchInput{
						UserID:      userID,
						PartNumbers: tc.partNumbers,
						SiteIDs:     tc.siteIDs,
					}
					storedSearch domain.Search
				)

				store.EXPECT().
					CreateSearch(ctx, mock.IsType(domain.Search{})).
					Run(func(_ context.Context, search domain.Search) {
						storedSearch = search
					}).
					Return(nil).
					Once()

				before := time.Now()
				got, err := uc.CreateSearch(ctx, in)
				after := time.Now()

				require.NoError(t, err)

				assert.Equal(t, storedSearch, got)
				assert.Equal(t, in.UserID, got.UserID)
				assert.NotEqual(t, uuid.Nil, got.ID)
				assert.WithinRange(t, got.Deadline,
					before.Add(cfg.SearchLifetime).Truncate(time.Millisecond),
					after.Add(cfg.SearchLifetime).Truncate(time.Millisecond))

				var (
					taskIDs     = make(map[uuid.UUID]struct{}, len(got.Tasks))
					taskDetails = make([]domain.Task, 0, len(got.Tasks))
				)
				for _, task := range got.Tasks {
					assert.NotEqual(t, uuid.Nil, task.ID)
					assert.NotContains(t, taskIDs, task.ID, "task IDs must be unique")
					taskIDs[task.ID] = struct{}{}

					task.ID = uuid.Nil
					taskDetails = append(taskDetails, task)
				}

				assert.ElementsMatch(t, tc.wantTasks, taskDetails)
			})
		}
	})

	t.Run("invalid_input", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name string
			in   usecase.CreateSearchInput
		}{
			{
				name: "rejects_missing_user",
				in: usecase.CreateSearchInput{
					PartNumbers: []string{"PN-1"},
					SiteIDs:     []sites.ID{sites.Aerobay},
				},
			},
			{
				name: "rejects_missing_parts",
				in: usecase.CreateSearchInput{
					UserID:  userID,
					SiteIDs: []sites.ID{sites.Aerobay},
				},
			},
			{
				name: "rejects_only_blank_parts",
				in: usecase.CreateSearchInput{
					UserID:      userID,
					PartNumbers: []string{"", " \t\n "},
					SiteIDs:     []sites.ID{sites.Aerobay},
				},
			},
			{
				name: "rejects_too_many_distinct_parts",
				in: usecase.CreateSearchInput{
					UserID:      userID,
					PartNumbers: []string{"PN-1", "PN-2", "PN-3"},
					SiteIDs:     []sites.ID{sites.Aerobay},
				},
			},
			{
				name: "rejects_part_exceeding_length_limit",
				in: usecase.CreateSearchInput{
					UserID:      userID,
					PartNumbers: []string{"PN-1", "PN-22"},
					SiteIDs:     []sites.ID{sites.Aerobay},
				},
			},
			{
				name: "rejects_missing_sites",
				in: usecase.CreateSearchInput{
					UserID:      userID,
					PartNumbers: []string{"PN-1"},
				},
			},
			{
				name: "rejects_disabled_site",
				in: usecase.CreateSearchInput{
					UserID:      userID,
					PartNumbers: []string{"PN-1"},
					SiteIDs:     []sites.ID{sites.Aerobay, sites.Dasi},
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					store = usecasemocks.NewStorage(t)
					uc    = usecase.New(store, cfg)
				)

				got, err := uc.CreateSearch(t.Context(), tc.in)

				assert.ErrorIs(t, err, apperror.ErrInvalidArgument)
				assert.Empty(t, got)
			})
		}
	})

	t.Run("storage_error", func(t *testing.T) {
		t.Parallel()

		var (
			ctx   = t.Context()
			store = usecasemocks.NewStorage(t)
			uc    = usecase.New(store, cfg)
			in    = usecase.CreateSearchInput{
				UserID:      userID,
				PartNumbers: []string{"PN-1"},
				SiteIDs:     []sites.ID{sites.Aerobay},
			}
			wantErr = errors.New("storage unavailable")
		)

		store.EXPECT().
			CreateSearch(ctx, mock.IsType(domain.Search{})).
			Return(wantErr).
			Once()

		got, err := uc.CreateSearch(ctx, in)

		assert.ErrorIs(t, err, wantErr)
		assert.Empty(t, got)
	})
}

func TestUseCase_GetSearch(t *testing.T) {
	t.Parallel()

	var (
		ownerID    = uuid.MustParse("10000000-0000-0000-0000-000000000001")
		otherID    = uuid.MustParse("10000000-0000-0000-0000-000000000002")
		storageErr = errors.New("storage unavailable")
	)
	testCases := []struct {
		name       string
		userID     *uuid.UUID
		storageErr error
		wantErr    error
	}{
		{
			name:   "returns_search_to_owner",
			userID: &ownerID,
		},
		{
			name: "skips_ownership_check_for_nil_user",
		},
		{
			name:    "rejects_different_owner",
			userID:  &otherID,
			wantErr: apperror.ErrSearchOwnerMismatch,
		},
		{
			name:       "returns_search_not_found",
			userID:     &ownerID,
			storageErr: apperror.ErrSearchNotFound,
			wantErr:    apperror.ErrSearchNotFound,
		},
		{
			name:       "propagates_storage_error",
			userID:     &ownerID,
			storageErr: storageErr,
			wantErr:    storageErr,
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
					ID:       uuid.MustParse("20000000-0000-0000-0000-000000000001"),
					UserID:   ownerID,
					Deadline: time.Date(2026, time.December, 5, 12, 0, 0, 0, time.UTC),
					Tasks: []domain.Task{
						{
							ID:         uuid.MustParse("30000000-0000-0000-0000-000000000001"),
							PartNumber: "PN-1",
							SiteID:     sites.Aerobay,
						},
					},
				}
			)

			store.EXPECT().
				GetSearch(ctx, search.ID).
				Return(search, tc.storageErr).
				Once()

			got, err := uc.GetSearch(ctx, search.ID, tc.userID)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
				assert.Empty(t, got)

				return
			}

			require.NoError(t, err)

			assert.Equal(t, search, got)
		})
	}
}
