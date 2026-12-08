package workflow_test

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	workflowmocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/workflow"
)

func TestGetSearch_GetSearch(t *testing.T) {
	t.Parallel()

	search := newTestSearch()
	testCases := []struct {
		name    string
		want    domain.Search
		wantErr error
	}{
		{
			name: "returns_search_with_ownership_check",
			want: search,
		},
		{
			name:    "propagates_usecase_error",
			wantErr: errors.New("get search failed"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				ctx = t.Context()
				uc  = workflowmocks.NewGetSearchUseCase(t)
				w   = workflow.NewGetSearch(uc)
				in  = workflow.GetSearchInput{
					SearchID: search.ID,
					UserID:   search.UserID,
				}
			)

			uc.EXPECT().
				GetSearch(ctx, in.SearchID, &in.UserID).
				Return(tc.want, tc.wantErr).
				Once()

			got, err := w.GetSearch(ctx, in)

			if tc.wantErr != nil {
				assert.ErrorIs(t, err, tc.wantErr)
			} else {
				assert.NoError(t, err)
			}

			assert.Equal(t, tc.want, got)
		})
	}
}
