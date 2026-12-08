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
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func TestHandler_CreateSearch(t *testing.T) {
	t.Parallel()

	t.Run("passes_request_and_maps_search", func(t *testing.T) {
		t.Parallel()

		var (
			ctx     = userContext(t.Context())
			starter = apimocks.NewSearchStarter(t)
			h       = newTestHandler(t, starter, nil, nil)
			search  = domain.Search{
				ID: uuid.MustParse(testSearchID),
				Tasks: []domain.Task{
					{ID: uuid.MustParse(testTaskID), PartNumber: "PN-1", SiteID: sites.Aerobay},
					{ID: uuid.MustParse("30000000-0000-0000-0000-000000000002"), PartNumber: "PN-2", SiteID: sites.SatAir},
				},
			}
		)
		starter.EXPECT().StartSearch(ctx, workflow.StartSearchInput{
			UserID:      uuid.MustParse(testUserID),
			PartNumbers: []string{"PN-1", "PN-2"},
			SiteIDs:     []sites.ID{sites.Aerobay, sites.SatAir},
		}).Return(search, nil).Once()

		got, err := h.CreateSearch(ctx, &pb.CreateSearchRequest{
			PartNumbers: []string{"PN-1", "PN-2"},
			SiteIds:     []uint32{uint32(sites.Aerobay), uint32(sites.SatAir)},
		})

		require.NoError(t, err)
		assert.Equal(t, &pb.CreateSearchResponse{Search: &pb.Search{
			SearchId: testSearchID,
			Tasks: []*pb.Task{
				{TaskId: testTaskID, PartNumber: "PN-1", SiteId: uint32(sites.Aerobay)},
				{TaskId: "30000000-0000-0000-0000-000000000002", PartNumber: "PN-2", SiteId: uint32(sites.SatAir)},
			},
		}}, got)
	})

	t.Run("maps_workflow_error_for_empty_request", func(t *testing.T) {
		t.Parallel()

		var (
			ctx     = userContext(t.Context())
			starter = apimocks.NewSearchStarter(t)
			h       = newTestHandler(t, starter, nil, nil)
		)
		starter.EXPECT().StartSearch(ctx, workflow.StartSearchInput{
			UserID:  uuid.MustParse(testUserID),
			SiteIDs: []sites.ID{},
		}).Return(domain.Search{}, fmt.Errorf("create: %w", apperror.ErrInvalidArgument)).Once()

		got, err := h.CreateSearch(ctx, &pb.CreateSearchRequest{})

		assert.Equal(t, codes.InvalidArgument, status.Code(err))
		assert.Nil(t, got)
	})

	t.Run("rejects_unauthenticated_request", func(t *testing.T) {
		t.Parallel()

		var (
			starter = apimocks.NewSearchStarter(t)
			h       = newTestHandler(t, starter, nil, nil)
		)

		got, err := h.CreateSearch(t.Context(), &pb.CreateSearchRequest{})

		assert.Equal(t, codes.Unauthenticated, status.Code(err))
		assert.Nil(t, got)
	})
}
