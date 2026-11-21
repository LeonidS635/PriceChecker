package models

import (
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/google/uuid"
)

// Task is a single part search request delivered via the task queue.
type Task struct {
	TaskID     uuid.UUID
	SearchID   uuid.UUID
	UserID     uuid.UUID
	SiteID     sites.ID
	PartNumber string
}
