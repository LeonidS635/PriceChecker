package workflow

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/usecase"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

type (
	StartSearchUseCase interface {
		// CreateSearch validates input and stores a search with its tasks.
		CreateSearch(ctx context.Context, in usecase.CreateSearchInput) (domain.Search, error)

		// SaveResult validates and saves a result against the supplied search.
		// Only the first result per task is kept; missing searches are ignored without error.
		SaveResult(ctx context.Context, search domain.Search, result domain.Result) error
	}

	TaskPublisher interface {
		// PublishTask publishes a task and waits for broker acknowledgment.
		PublishTask(ctx context.Context, searchID, userID uuid.UUID, task domain.Task) error
	}
)

type StartSearchConfig struct {
	StartSearchTimeout time.Duration
}

type StartSearch struct {
	usecase   StartSearchUseCase
	publisher TaskPublisher
	cfg       StartSearchConfig
	log       *slog.Logger
}

func NewStartSearch(uc StartSearchUseCase, publisher TaskPublisher, cfg StartSearchConfig, log *slog.Logger) *StartSearch {
	return &StartSearch{
		usecase:   uc,
		publisher: publisher,
		cfg:       cfg,
		log:       log,
	}
}

type StartSearchInput struct {
	UserID      uuid.UUID
	PartNumbers []string
	SiteIDs     []sites.ID
}

func (s *StartSearch) StartSearch(ctx context.Context, in StartSearchInput) (domain.Search, error) {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.StartSearchTimeout)
	defer cancel()

	search, err := s.usecase.CreateSearch(ctx, usecase.CreateSearchInput{
		UserID:      in.UserID,
		PartNumbers: in.PartNumbers,
		SiteIDs:     in.SiteIDs,
	})
	if err != nil {
		return domain.Search{}, fmt.Errorf("start search: %w", err)
	}

	s.log.Info("search created", "user_id", search.UserID, "search_id", search.ID,
		"task_count", len(search.Tasks), "site_ids", in.SiteIDs, "deadline", search.Deadline)

	for _, task := range search.Tasks {
		if err := s.processTask(ctx, search, task); err != nil {
			return domain.Search{}, fmt.Errorf("start search %s, task %s: %w", search.ID, task.ID, err)
		}
	}

	return search, nil
}

func (s *StartSearch) processTask(ctx context.Context, search domain.Search, task domain.Task) error {
	if err := s.publisher.PublishTask(ctx, search.ID, search.UserID, task); err != nil {
		s.log.Error("task publication failed", "search_id", search.ID, "task_id", task.ID,
			"site_id", task.SiteID, "error", err)

		result := domain.Result{
			SearchID: search.ID,
			TaskID:   task.ID,
			Error: &domain.ResultError{
				Code:    "publish_failed",
				Message: "Could not submit the task for execution",
			},
		}

		return s.usecase.SaveResult(ctx, search, result)
	}

	return nil
}
