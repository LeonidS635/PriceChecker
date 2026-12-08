package redis

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/rueidis"
	"github.com/redis/rueidis/rueidiscompat"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage"
)

type Config struct {
	URL              string
	BlockingPoolSize int
}

type Repository struct {
	client   rueidis.Client
	commands rueidiscompat.Cmdable
}

var _ storage.Repository = (*Repository)(nil)

func New(ctx context.Context, cfg Config) (*Repository, error) {
	options, err := rueidis.ParseURL(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("parse URL: %w", err)
	}

	options.BlockingPoolSize = cfg.BlockingPoolSize
	// Early cancellation of XREAD must interrupt the wait even when its
	// context has a later deadline. This requires pipeline mode in rueidis.
	options.AlwaysPipelining = true

	if deadline, ok := ctx.Deadline(); ok {
		timeout := time.Until(deadline)
		if timeout <= 0 {
			return nil, fmt.Errorf("create client: %w", context.DeadlineExceeded)
		}
		options.Dialer.Timeout = timeout
	}

	client, err := rueidis.NewClient(options)
	if err != nil {
		return nil, fmt.Errorf("create client: %w", err)
	}

	commands := rueidiscompat.NewAdapter(client)

	if err := commands.Ping(ctx).Err(); err != nil {
		client.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}

	return &Repository{
		client:   client,
		commands: commands,
	}, nil
}

func (r *Repository) Close() {
	r.client.Close()
}
