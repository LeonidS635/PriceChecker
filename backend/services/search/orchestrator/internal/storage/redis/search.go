package redis

import (
	"context"
	_ "embed"
	"fmt"
	"time"

	"github.com/redis/rueidis/rueidiscompat"
)

//go:embed scripts/create_search.lua
var createSearchSource string

var createSearchScript = rueidiscompat.NewScript(createSearchSource)

func (r *Repository) CreateSearch(ctx context.Context, searchID string, fields map[string]string, expiresAt time.Time) error {
	args := make([]any, 0, 1+2*len(fields))

	args = append(args, expiresAt.UnixMilli())
	for field, value := range fields {
		args = append(args, field, value)
	}

	err := createSearchScript.Run(
		ctx,
		r.commands,
		[]string{searchKey(searchID), resultsKey(searchID), resultIndexKey(searchID)},
		args...,
	).Err()
	if err != nil {
		return fmt.Errorf("create search: %w", err)
	}

	return nil
}

func (r *Repository) GetSearch(ctx context.Context, searchID string) (map[string]string, error) {
	fields, err := r.commands.HGetAll(ctx, searchKey(searchID)).Result()
	if err != nil {
		return nil, fmt.Errorf("get search: %w", err)
	}

	return fields, nil
}
