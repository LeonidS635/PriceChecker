package redis

import (
	"context"
	_ "embed"
	"errors"
	"fmt"

	"github.com/redis/rueidis/rueidiscompat"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage"
)

//go:embed scripts/append_result.lua
var appendResultSource string

var appendResultScript = rueidiscompat.NewScript(appendResultSource)

func (r *Repository) AppendResult(ctx context.Context, searchID, deduplicationKey string, payload []byte) error {
	err := appendResultScript.Run(
		ctx,
		r.commands,
		[]string{resultsKey(searchID), resultIndexKey(searchID)},
		deduplicationKey,
		string(payload),
	).Err()

	// A nil reply means the stream or index is missing; the append is a no-op.
	if err != nil && !errors.Is(err, rueidiscompat.Nil) {
		return fmt.Errorf("append result: %w", err)
	}

	return nil
}

func (r *Repository) ReadResults(ctx context.Context, searchID string, afterCursor string) ([]storage.ResultEntry, error) {
	if afterCursor == "" {
		afterCursor = "0-0"
	}

	streams, err := r.commands.XRead(ctx, rueidiscompat.XReadArgs{
		Streams: []string{resultsKey(searchID), afterCursor},
		Count:   64,
		Block:   0,
	}).Result()
	if err != nil {
		return nil, fmt.Errorf("read results: %w", err)
	}

	var entries []storage.ResultEntry
	for _, stream := range streams {
		for _, entry := range stream.Messages {
			payload, ok := entry.Values["payload"].(string)
			if !ok {
				return nil, fmt.Errorf("read results: result %s has no payload", entry.ID)
			}

			entries = append(entries, storage.ResultEntry{Cursor: entry.ID, Payload: []byte(payload)})
		}
	}

	return entries, nil
}
