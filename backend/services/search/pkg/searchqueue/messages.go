package searchqueue

import (
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
)

// TaskMessage is the NATS wire format for a single search task.
type TaskMessage struct {
	TaskID     uuid.UUID `json:"task_id"`
	SearchID   uuid.UUID `json:"search_id"`
	UserID     uuid.UUID `json:"user_id"`
	SiteID     uint32    `json:"site_id"`
	PartNumber string    `json:"part_number"`
}

// ResultMessage is the NATS wire format for a terminal search result.
type ResultMessage struct {
	TaskID     uuid.UUID       `json:"task_id"`
	SearchID   uuid.UUID       `json:"search_id"`
	SiteID     uint32          `json:"site_id"`
	PartNumber string          `json:"part_number"`
	Offers     []OfferMessage  `json:"offers"`
	Error      *ResultErrorMsg `json:"error,omitempty"`
}

type ResultErrorMsg struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details string `json:"details,omitempty"`
}

type PriceMessage struct {
	Dollars uint32 `json:"dollars"`
	Cents   uint32 `json:"cents"`
}

type OfferMessage struct {
	PartNumber       string        `json:"part_number"`
	Description      *string       `json:"description,omitempty"`
	Price            *PriceMessage `json:"price,omitempty"`
	QTY              *int32        `json:"qty,omitempty"`
	ConditionCode    *int32        `json:"condition_code,omitempty"`
	Warehouse        *string       `json:"warehouse,omitempty"`
	LeadTime         *string       `json:"lead_time,omitempty"`
	Interchangeable  []string      `json:"interchangeable,omitempty"`
	OtherInformation []string      `json:"other_information,omitempty"`
}

func EncodeTask(msg TaskMessage) ([]byte, error) {
	if err := msg.Validate(); err != nil {
		return nil, err
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("marshal task message: %w", err)
	}
	return data, nil
}

func DecodeTask(data []byte) (TaskMessage, error) {
	var msg TaskMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return TaskMessage{}, fmt.Errorf("unmarshal task message: %w", err)
	}
	if err := msg.Validate(); err != nil {
		return TaskMessage{}, err
	}
	return msg, nil
}

func EncodeResult(msg ResultMessage) ([]byte, error) {
	if err := msg.Validate(); err != nil {
		return nil, err
	}
	if msg.Offers == nil {
		msg.Offers = []OfferMessage{}
	}
	data, err := json.Marshal(msg)
	if err != nil {
		return nil, fmt.Errorf("marshal result message: %w", err)
	}
	return data, nil
}

func DecodeResult(data []byte) (ResultMessage, error) {
	var msg ResultMessage
	if err := json.Unmarshal(data, &msg); err != nil {
		return ResultMessage{}, fmt.Errorf("unmarshal result message: %w", err)
	}
	if msg.Offers == nil {
		msg.Offers = []OfferMessage{}
	}
	if err := msg.Validate(); err != nil {
		return ResultMessage{}, err
	}
	return msg, nil
}

func (m TaskMessage) Validate() error {
	if m.TaskID == uuid.Nil {
		return fmt.Errorf("task_id is required")
	}
	if m.SearchID == uuid.Nil {
		return fmt.Errorf("search_id is required")
	}
	if m.UserID == uuid.Nil {
		return fmt.Errorf("user_id is required")
	}
	if m.PartNumber == "" {
		return fmt.Errorf("part_number is required")
	}
	return nil
}

func (m ResultMessage) Validate() error {
	if m.TaskID == uuid.Nil {
		return fmt.Errorf("task_id is required")
	}
	if m.SearchID == uuid.Nil {
		return fmt.Errorf("search_id is required")
	}
	if m.PartNumber == "" {
		return fmt.Errorf("part_number is required")
	}
	return nil
}
