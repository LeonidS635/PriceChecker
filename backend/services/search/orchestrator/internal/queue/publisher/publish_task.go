package publisher

import (
	"context"

	"github.com/google/uuid"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/searchqueue"
)

func (p *Publisher) PublishTask(ctx context.Context, searchID, userID uuid.UUID, task domain.Task) error {
	data, err := searchqueue.EncodeTask(searchqueue.TaskMessage{
		TaskID:     task.ID,
		SearchID:   searchID,
		UserID:     userID,
		SiteID:     uint32(task.SiteID),
		PartNumber: task.PartNumber,
	})
	if err != nil {
		return err
	}

	return p.publisher.Publish(ctx, task.SiteID, task.ID.String(), data)
}
