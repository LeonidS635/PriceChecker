package domain

import (
	"time"

	"github.com/google/uuid"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

type Task struct {
	ID         uuid.UUID
	PartNumber string
	SiteID     sites.ID
}

type Search struct {
	ID       uuid.UUID
	UserID   uuid.UUID
	Deadline time.Time
	Tasks    []Task
}

func (s Search) HasTask(taskID uuid.UUID) bool {
	for _, task := range s.Tasks {
		if task.ID == taskID {
			return true
		}
	}

	return false
}
