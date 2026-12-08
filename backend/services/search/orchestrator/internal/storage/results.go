package storage

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
)

func (s *Store) AppendResult(ctx context.Context, result domain.Result) error {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.OperationTimeout)
	defer cancel()

	payload, err := json.Marshal(resultToDTO(result))
	if err != nil {
		return fmt.Errorf("append result: %w", err)
	}

	return s.repository.AppendResult(ctx, result.SearchID.String(), result.TaskID.String(), payload)
}

func (s *Store) ReadResults(ctx context.Context, searchID uuid.UUID, after *domain.ResultPosition) ([]domain.ResultRecord, error) {
	if after == nil {
		after = &domain.ResultPosition{}
	}

	entries, err := s.repository.ReadResults(ctx, searchID.String(), after.Cursor)
	if err != nil {
		return nil, err
	}

	records := make([]domain.ResultRecord, 0, len(entries))
	for i, entry := range entries {
		var dto resultDTO
		if err := json.Unmarshal(entry.Payload, &dto); err != nil {
			return nil, fmt.Errorf("read results: %s: %w", entry.Cursor, err)
		}

		records = append(records, domain.ResultRecord{
			Position: domain.ResultPosition{
				Cursor: entry.Cursor,
				Offset: after.Offset + uint64(i) + 1,
			},
			Result: resultFromDTO(searchID, dto),
		})
	}

	return records, nil
}
