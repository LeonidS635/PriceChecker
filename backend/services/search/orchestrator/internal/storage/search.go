package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	"github.com/google/uuid"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain/apperror"
)

func (s *Store) CreateSearch(ctx context.Context, search domain.Search) error {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.OperationTimeout)
	defer cancel()

	fields, err := encodeSearchFields(search)
	if err != nil {
		return fmt.Errorf("create search: %w", err)
	}

	return s.repository.CreateSearch(ctx, search.ID.String(), fields, search.Deadline)
}

func (s *Store) GetSearch(ctx context.Context, searchID uuid.UUID) (domain.Search, error) {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.OperationTimeout)
	defer cancel()

	fields, err := s.repository.GetSearch(ctx, searchID.String())
	if err != nil {
		return domain.Search{}, err
	}

	if len(fields) == 0 {
		return domain.Search{}, apperror.ErrSearchNotFound
	}

	search, err := decodeSearchFields(searchID, fields)
	if err != nil {
		return domain.Search{}, fmt.Errorf("get search: %w", err)
	}

	return search, nil
}

func encodeSearchFields(search domain.Search) (map[string]string, error) {
	tasks := make([]taskDTO, 0, len(search.Tasks))
	for _, task := range search.Tasks {
		tasks = append(tasks, taskDTO{
			ID:         task.ID,
			PartNumber: task.PartNumber,
			SiteID:     task.SiteID,
		})
	}

	payload, err := json.Marshal(tasks)
	if err != nil {
		return nil, fmt.Errorf("encode search fields: %w", err)
	}

	return map[string]string{
		"user_id":  search.UserID.String(),
		"deadline": strconv.FormatInt(search.Deadline.UnixMilli(), 10),
		"tasks":    string(payload),
	}, nil
}

func decodeSearchFields(searchID uuid.UUID, fields map[string]string) (domain.Search, error) {
	owner, err := uuid.Parse(fields["user_id"])
	if err != nil {
		return domain.Search{}, fmt.Errorf("decode search fields: user_id: %w", err)
	}

	deadline, err := strconv.ParseInt(fields["deadline"], 10, 64)
	if err != nil {
		return domain.Search{}, fmt.Errorf("decode search fields: deadline: %w", err)
	}

	var tasks []taskDTO
	if err := json.Unmarshal([]byte(fields["tasks"]), &tasks); err != nil {
		return domain.Search{}, fmt.Errorf("decode search fields: tasks: %w", err)
	}

	search := domain.Search{
		ID:       searchID,
		UserID:   owner,
		Deadline: time.UnixMilli(deadline),
		Tasks:    make([]domain.Task, 0, len(tasks)),
	}

	for _, task := range tasks {
		search.Tasks = append(search.Tasks, domain.Task{
			ID:         task.ID,
			PartNumber: task.PartNumber,
			SiteID:     task.SiteID,
		})
	}

	return search, nil
}
