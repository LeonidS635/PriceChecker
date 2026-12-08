package grpc

import (
	"context"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func (h *Handler) CreateSearch(ctx context.Context, req *pb.CreateSearchRequest) (*pb.CreateSearchResponse, error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	siteIDs := make([]sites.ID, 0, len(req.GetSiteIds()))
	for _, id := range req.GetSiteIds() {
		siteIDs = append(siteIDs, sites.ID(id))
	}

	search, err := h.searchStarter.StartSearch(ctx, workflow.StartSearchInput{
		UserID:      userID,
		PartNumbers: req.GetPartNumbers(),
		SiteIDs:     siteIDs,
	})
	if err != nil {
		return nil, h.errToGRPC(err, "create_search", userID, nil)
	}

	return &pb.CreateSearchResponse{Search: searchToProto(search)}, nil
}

func searchToProto(search domain.Search) *pb.Search {
	tasks := make([]*pb.Task, 0, len(search.Tasks))
	for _, task := range search.Tasks {
		tasks = append(tasks, &pb.Task{
			TaskId:     task.ID.String(),
			PartNumber: task.PartNumber,
			SiteId:     uint32(task.SiteID),
		})
	}

	return &pb.Search{
		SearchId: search.ID.String(),
		Tasks:    tasks,
	}
}
