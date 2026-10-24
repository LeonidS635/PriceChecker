package queue

import (
	"encoding/json"
	"fmt"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
	"github.com/google/uuid"
)

type taskMessage struct {
	TaskID     string `json:"task_id"`
	RequestID  string `json:"request_id"`
	UserID     string `json:"user_id"`
	SiteID     uint32 `json:"site_id"`
	PartNumber string `json:"part_number"`
}

func (m taskMessage) toDomain() (models.Task, error) {
	if m.TaskID == "" {
		return models.Task{}, fmt.Errorf("task_id is required")
	}
	if m.RequestID == "" {
		return models.Task{}, fmt.Errorf("request_id is required")
	}
	if m.PartNumber == "" {
		return models.Task{}, fmt.Errorf("part_number is required")
	}

	userID, err := uuid.Parse(m.UserID)
	if err != nil {
		return models.Task{}, fmt.Errorf("invalid user_id: %w", err)
	}

	return models.Task{
		TaskID:     m.TaskID,
		RequestID:  m.RequestID,
		UserID:     userID,
		SiteID:     sites.ID(m.SiteID),
		PartNumber: m.PartNumber,
	}, nil
}

func decodeTask(data []byte) (models.Task, error) {
	var wire taskMessage
	if err := json.Unmarshal(data, &wire); err != nil {
		return models.Task{}, fmt.Errorf("unmarshal task message: %w", err)
	}
	return wire.toDomain()
}

type resultMessage struct {
	TaskID     string          `json:"task_id"`
	RequestID  string          `json:"request_id"`
	SiteID     uint32          `json:"site_id"`
	PartNumber string          `json:"part_number"`
	Offers     []offerMessage  `json:"offers"`
	Error      *resultErrorMsg `json:"error,omitempty"`
}

type resultErrorMsg struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

type offerMessage struct {
	PartNumber       string   `json:"part_number"`
	Description      string   `json:"description"`
	Price            float32  `json:"price"`
	QTY              int      `json:"qty"`
	Condition        int      `json:"condition_id"`
	Warehouse        string   `json:"warehouse"`
	LeadTime         string   `json:"lead_time"`
	Interchangeable  []string `json:"interchangeable"`
	OtherInformation []string `json:"other_information"`
}

func fromDomain(r models.Result) resultMessage {
	offers := make([]offerMessage, len(r.Offers))
	for i, o := range r.Offers {
		offers[i] = offerMessage{
			PartNumber:       o.PartNumber,
			Description:      o.Description,
			Price:            o.Price,
			QTY:              o.QTY,
			Condition:        int(o.Condition),
			Warehouse:        o.Warehouse,
			LeadTime:         o.LeadTime,
			Interchangeable:  o.Interchangeable,
			OtherInformation: o.OtherInformation,
		}
	}

	msg := resultMessage{
		TaskID:     r.TaskID,
		RequestID:  r.RequestID,
		SiteID:     uint32(r.SiteID),
		PartNumber: r.PartNumber,
		Offers:     offers,
	}
	if msg.Offers == nil {
		msg.Offers = []offerMessage{}
	}
	if r.Error != nil {
		msg.Error = &resultErrorMsg{
			Code:    string(r.Error.Code),
			Message: r.Error.Message,
			Details: r.Error.Details,
		}
	}

	return msg
}
