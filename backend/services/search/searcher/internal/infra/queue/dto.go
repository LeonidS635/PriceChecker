package queue

import (
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/searchqueue"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
)

func taskToModel(data []byte) (models.Task, error) {
	wire, err := searchqueue.DecodeTask(data)
	if err != nil {
		return models.Task{}, err
	}

	return models.Task{
		TaskID:     wire.TaskID,
		SearchID:   wire.SearchID,
		UserID:     wire.UserID,
		SiteID:     sites.ID(wire.SiteID),
		PartNumber: wire.PartNumber,
	}, nil
}

func resultToMsg(r models.Result) searchqueue.ResultMessage {
	offers := make([]searchqueue.OfferMessage, len(r.Offers))
	for i, o := range r.Offers {
		offers[i] = searchqueue.OfferMessage{
			PartNumber:       o.PartNumber,
			Description:      o.Description,
			Price:            (*searchqueue.PriceMessage)(o.Price),
			QTY:              o.QTY,
			ConditionCode:    (*int32)(o.ConditionCode),
			Warehouse:        o.Warehouse,
			LeadTime:         o.LeadTime,
			Interchangeable:  o.Interchangeable,
			OtherInformation: o.OtherInformation,
		}
	}

	msg := searchqueue.ResultMessage{
		TaskID:     r.TaskID,
		SearchID:   r.SearchID,
		SiteID:     uint32(r.SiteID),
		PartNumber: r.PartNumber,
		Offers:     offers,
	}
	if r.Error != nil {
		msg.Error = &searchqueue.ResultErrorMsg{
			Code:    string(r.Error.Code),
			Message: r.Error.Message,
			Details: r.Error.Details,
		}
	}

	return msg
}
