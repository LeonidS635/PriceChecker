package storage

import (
	"github.com/google/uuid"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

type taskDTO struct {
	ID         uuid.UUID `json:"task_id"`
	PartNumber string    `json:"part_number"`
	SiteID     sites.ID  `json:"site_id"`
}

type resultDTO struct {
	TaskID uuid.UUID  `json:"task_id"`
	Offers []offerDTO `json:"offers"`
	Error  *errorDTO  `json:"error,omitempty"`
}

type errorDTO struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type priceDTO struct {
	Dollars uint32 `json:"dollars"`
	Cents   uint32 `json:"cents"`
}

type offerDTO struct {
	PartNumber       string    `json:"part_number"`
	Description      *string   `json:"description,omitempty"`
	Price            *priceDTO `json:"price,omitempty"`
	QTY              *int32    `json:"qty,omitempty"`
	ConditionCode    *int32    `json:"condition_code,omitempty"`
	Warehouse        *string   `json:"warehouse,omitempty"`
	LeadTime         *string   `json:"lead_time,omitempty"`
	Interchangeable  []string  `json:"interchangeable,omitempty"`
	OtherInformation []string  `json:"other_information,omitempty"`
}

func resultToDTO(result domain.Result) resultDTO {
	dto := resultDTO{
		TaskID: result.TaskID,
		Offers: make([]offerDTO, 0, len(result.Offers)),
	}

	for _, offer := range result.Offers {
		item := offerDTO{
			PartNumber:       offer.PartNumber,
			Description:      offer.Description,
			QTY:              offer.QTY,
			ConditionCode:    offer.ConditionCode,
			Warehouse:        offer.Warehouse,
			LeadTime:         offer.LeadTime,
			Interchangeable:  offer.Interchangeable,
			OtherInformation: offer.OtherInformation,
		}

		if offer.Price != nil {
			item.Price = &priceDTO{Dollars: offer.Price.Dollars, Cents: offer.Price.Cents}
		}

		dto.Offers = append(dto.Offers, item)
	}

	if result.Error != nil {
		dto.Error = &errorDTO{Code: result.Error.Code, Message: result.Error.Message}
	}

	return dto
}

func resultFromDTO(searchID uuid.UUID, dto resultDTO) domain.Result {
	result := domain.Result{
		SearchID: searchID,
		TaskID:   dto.TaskID,
		Offers:   make([]domain.Offer, 0, len(dto.Offers)),
	}

	for _, offer := range dto.Offers {
		item := domain.Offer{
			PartNumber:       offer.PartNumber,
			Description:      offer.Description,
			QTY:              offer.QTY,
			ConditionCode:    offer.ConditionCode,
			Warehouse:        offer.Warehouse,
			LeadTime:         offer.LeadTime,
			Interchangeable:  offer.Interchangeable,
			OtherInformation: offer.OtherInformation,
		}

		if offer.Price != nil {
			item.Price = &domain.Price{Dollars: offer.Price.Dollars, Cents: offer.Price.Cents}
		}

		result.Offers = append(result.Offers, item)
	}

	if dto.Error != nil {
		result.Error = &domain.ResultError{Code: dto.Error.Code, Message: dto.Error.Message}
	}

	return result
}
