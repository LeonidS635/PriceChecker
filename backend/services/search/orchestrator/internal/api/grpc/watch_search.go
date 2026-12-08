package grpc

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
)

func (h *Handler) StopWatches() {
	h.stopWatches()
}

func (h *Handler) WatchSearch(req *pb.WatchSearchRequest, stream pb.Orchestrator_WatchSearchServer) error {
	ctx := stream.Context()

	userID, err := getUserIDFromContext(ctx)
	if err != nil {
		return err
	}

	searchID, err := uuid.Parse(req.GetSearchId())
	if err != nil || searchID == uuid.Nil {
		return status.Error(codes.InvalidArgument, "invalid search_id")
	}

	var after *domain.ResultPosition
	if req.AfterCursor != nil {
		position, err := h.decodeCursor(searchID, *req.AfterCursor)
		if err != nil {
			return err
		}
		after = &position
	}

	select {
	case h.watchSlots <- struct{}{}:
		defer func() { <-h.watchSlots }()
	default:
		return status.Error(codes.ResourceExhausted, "too many active search subscriptions")
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	stop := context.AfterFunc(h.watchesCtx, cancel)
	defer stop()

	err = h.searchWatcher.WatchSearch(ctx, workflow.WatchSearchInput{
		UserID:   userID,
		SearchID: searchID,
		After:    after,
	}, &searchStream{stream: stream, handler: h})

	err = h.errToGRPC(err, "watch_search", userID, &searchID)

	// If the context was canceled due to orchestrator shutdown, return Unavailable instead of Canceled.
	if status.Code(err) == codes.Canceled && h.watchesCtx.Err() != nil {
		return status.Error(codes.Unavailable, "orchestrator is shutting down")
	}

	return err
}
