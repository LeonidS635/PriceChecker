package grpc

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
)

func (h *Handler) GetSearch(ctx context.Context, req *pb.GetSearchRequest) (*pb.GetSearchResponse, error) {
	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}

	searchID, err := uuid.Parse(req.GetSearchId())
	if err != nil || searchID == uuid.Nil {
		return nil, status.Error(codes.InvalidArgument, "invalid search_id")
	}

	search, err := h.searchGetter.GetSearch(ctx, workflow.GetSearchInput{
		UserID:   userID,
		SearchID: searchID,
	})
	if err != nil {
		return nil, h.errToGRPC(err, "get_search", userID, &searchID)
	}

	return &pb.GetSearchResponse{Search: searchToProto(search)}, nil
}
