package publisher

import (
	"context"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

type MessagePublisher interface {
	// Publish sends a message to the site's queue.
	Publish(ctx context.Context, siteID sites.ID, deduplicationKey string, msg []byte) error
}

type Publisher struct {
	publisher MessagePublisher
}

func New(publisher MessagePublisher) *Publisher {
	return &Publisher{
		publisher: publisher,
	}
}
