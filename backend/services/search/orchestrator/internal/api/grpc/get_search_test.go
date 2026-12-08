package grpc

import (
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	apimocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/api/grpc"
	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
)

func TestHandler_GetSearch(t *testing.T) {
	t.Parallel()

	t.Run("calls_workflow", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name        string
			workflowErr error
			wantCode    codes.Code
		}{
			{
				name: "returns_search",
			},
			{
				name:        "maps_workflow_error",
				workflowErr: fmt.Errorf("get: %w", apperror.ErrSearchOwnerMismatch),
				wantCode:    codes.PermissionDenied,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx    = userContext(t.Context())
					getter = apimocks.NewSearchGetter(t)
					h      = newTestHandler(t, nil, getter, nil)
					search = domain.Search{ID: uuid.MustParse(testSearchID)}
				)
				getter.EXPECT().GetSearch(ctx, workflow.GetSearchInput{
					UserID:   uuid.MustParse(testUserID),
					SearchID: search.ID,
				}).Return(search, tc.workflowErr).Once()

				got, err := h.GetSearch(ctx, &pb.GetSearchRequest{SearchId: testSearchID})

				if tc.workflowErr != nil {
					assert.Equal(t, tc.wantCode, status.Code(err))
					assert.Nil(t, got)

					return
				}

				require.NoError(t, err)
				assert.Equal(t, &pb.GetSearchResponse{Search: &pb.Search{
					SearchId: testSearchID,
					Tasks:    []*pb.Task{},
				}}, got)
			})
		}
	})

	t.Run("rejects_invalid_search_id", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name     string
			searchID string
		}{
			{
				name: "missing",
			},
			{
				name:     "malformed",
				searchID: "invalid",
			},
			{
				name:     "zero",
				searchID: uuid.Nil.String(),
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					getter = apimocks.NewSearchGetter(t)
					h      = newTestHandler(t, nil, getter, nil)
				)

				got, err := h.GetSearch(userContext(t.Context()), &pb.GetSearchRequest{SearchId: tc.searchID})

				assert.Equal(t, codes.InvalidArgument, status.Code(err))
				assert.Nil(t, got)
			})
		}
	})

	t.Run("rejects_unauthenticated_request", func(t *testing.T) {
		t.Parallel()

		var (
			getter = apimocks.NewSearchGetter(t)
			h      = newTestHandler(t, nil, getter, nil)
		)

		got, err := h.GetSearch(t.Context(), &pb.GetSearchRequest{SearchId: testSearchID})

		assert.Equal(t, codes.Unauthenticated, status.Code(err))
		assert.Nil(t, got)
	})
}
