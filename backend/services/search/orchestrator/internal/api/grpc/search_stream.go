package grpc

import (
	"context"
	"fmt"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
)

type searchStream struct {
	stream  pb.Orchestrator_WatchSearchServer
	handler *Handler
}

var _ workflow.SearchStream = (*searchStream)(nil)

func (s *searchStream) SendResult(ctx context.Context, record domain.ResultRecord) error {
	result, err := s.handler.resultToProto(record)
	if err != nil {
		return fmt.Errorf("send result: %w", err)
	}

	err = s.send(ctx, &pb.WatchSearchResponse{
		Result: result,
	})
	if err != nil {
		return fmt.Errorf("send result: %w", err)
	}

	return nil
}

func (s *searchStream) send(ctx context.Context, response *pb.WatchSearchResponse) error {
	// gRPC Send uses the original RPC context, which can outlive the search.
	// Returning on our deadline lets the handler close the RPC and unblock a
	// send stalled by client flow control.
	sent := make(chan error, 1)
	go func() { sent <- s.stream.Send(response) }()

	select {
	case err := <-sent:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (h *Handler) resultToProto(record domain.ResultRecord) (*pb.Result, error) {
	result := record.Result

	cursor, err := h.encodeCursor(result.SearchID, record.Position)
	if err != nil {
		return nil, fmt.Errorf("encode cursor: %w", err)
	}

	message := &pb.Result{
		TaskId: result.TaskID.String(),
		Cursor: cursor,
	}

	if result.Error == nil {
		offers := make([]*pb.Offer, 0, len(result.Offers))
		for _, offer := range result.Offers {
			item := &pb.Offer{
				PartNumber:       offer.PartNumber,
				Description:      offer.Description,
				Qty:              offer.QTY,
				ConditionCode:    offer.ConditionCode,
				Warehouse:        offer.Warehouse,
				LeadTime:         offer.LeadTime,
				Interchangeable:  offer.Interchangeable,
				OtherInformation: offer.OtherInformation,
			}
			if offer.Price != nil {
				item.Price = &pb.Price{Dollars: offer.Price.Dollars, Cents: offer.Price.Cents}
			}

			offers = append(offers, item)
		}

		message.Offers = offers
	} else {
		message.Error = &pb.ResultError{
			Code:    result.Error.Code,
			Message: result.Error.Message,
		}
	}

	return message, nil
}
