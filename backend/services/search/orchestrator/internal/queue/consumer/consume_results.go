package consumer

import (
	"context"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/searchqueue"
)

func (c *Consumer) Run(ctx context.Context) error {
	return c.source.Run(ctx, c)
}

func (c *Consumer) Handle(ctx context.Context, msg []byte) (bool, error) {
	wire, err := searchqueue.DecodeResult(msg)
	if err != nil {
		c.log.Warn("invalid message", "error", err)
		return false, nil
	}

	return true, c.saver.SaveResult(ctx, resultFromMessage(wire))
}

func resultFromMessage(msg searchqueue.ResultMessage) domain.Result {
	result := domain.Result{
		SearchID: msg.SearchID,
		TaskID:   msg.TaskID,
		Offers:   make([]domain.Offer, 0, len(msg.Offers)),
	}

	for _, o := range msg.Offers {
		offer := domain.Offer{
			PartNumber:       o.PartNumber,
			Description:      o.Description,
			QTY:              o.QTY,
			ConditionCode:    o.ConditionCode,
			Warehouse:        o.Warehouse,
			LeadTime:         o.LeadTime,
			Interchangeable:  o.Interchangeable,
			OtherInformation: o.OtherInformation,
		}

		if o.Price != nil {
			offer.Price = &domain.Price{Dollars: o.Price.Dollars, Cents: o.Price.Cents}
		}

		result.Offers = append(result.Offers, offer)
	}

	if msg.Error != nil {
		result.Error = &domain.ResultError{Code: msg.Error.Code, Message: msg.Error.Message}
	}

	return result
}
