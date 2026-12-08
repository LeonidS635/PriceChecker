package workflow

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
)

type (
	WatchSearchUseCase interface {
		// GetSearch loads a search; nil userID skips the ownership check.
		GetSearch(ctx context.Context, searchID uuid.UUID, userID *uuid.UUID) (domain.Search, error)

		// ReadResults reads after the position, waiting for results or ctx cancellation.
		// A nil position starts from the beginning.
		ReadResults(ctx context.Context, search domain.Search, after *domain.ResultPosition) ([]domain.ResultRecord, error)
	}

	SearchStream interface {
		SendResult(ctx context.Context, result domain.ResultRecord) error
	}
)

type WatchSearch struct {
	usecase WatchSearchUseCase
}

func NewWatchSearch(uc WatchSearchUseCase) *WatchSearch {
	return &WatchSearch{usecase: uc}
}

type WatchSearchInput struct {
	SearchID uuid.UUID
	UserID   uuid.UUID
	After    *domain.ResultPosition
}

func (s *WatchSearch) WatchSearch(ctx context.Context, in WatchSearchInput, stream SearchStream) error {
	search, err := s.usecase.GetSearch(ctx, in.SearchID, &in.UserID)
	if err != nil {
		return fmt.Errorf("watch search: %w", err)
	}

	ctx, cancel := context.WithDeadline(ctx, search.Deadline)
	defer cancel()

	for position := in.After; position == nil || position.Offset < uint64(len(search.Tasks)); {
		records, err := s.usecase.ReadResults(ctx, search, position)
		if err != nil {
			return fmt.Errorf("watch search: %w", err)
		}

		for _, record := range records {
			if err := stream.SendResult(ctx, record); err != nil {
				return fmt.Errorf("watch search: %w", err)
			}

			position = &record.Position
		}
	}

	return nil
}
