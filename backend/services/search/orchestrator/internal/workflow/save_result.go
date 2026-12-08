package workflow

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain/apperror"
)

type SaveResultUseCase interface {
	// GetSearch loads a search; nil userID skips the ownership check.
	GetSearch(ctx context.Context, searchID uuid.UUID, userID *uuid.UUID) (domain.Search, error)

	// SaveResult validates and saves a result against the supplied search.
	// Only the first result per task is kept; missing searches are ignored without error.
	SaveResult(ctx context.Context, search domain.Search, result domain.Result) error
}

type SaveResultConfig struct {
	SaveResultTimeout time.Duration
}

type SaveResult struct {
	usecase SaveResultUseCase
	cfg     SaveResultConfig
	log     *slog.Logger
}

func NewSaveResult(uc SaveResultUseCase, cfg SaveResultConfig, log *slog.Logger) *SaveResult {
	return &SaveResult{
		usecase: uc,
		cfg:     cfg,
		log:     log,
	}
}

func (s *SaveResult) SaveResult(ctx context.Context, result domain.Result) error {
	ctx, cancel := context.WithTimeout(ctx, s.cfg.SaveResultTimeout)
	defer cancel()

	search, err := s.usecase.GetSearch(ctx, result.SearchID, nil)
	if err != nil {
		switch {
		case errors.Is(err, apperror.ErrSearchNotFound):
			s.log.Warn("ignore result for missing search", "search_id", result.SearchID, "task_id", result.TaskID, "error", err)
			return nil

		default:
			return fmt.Errorf("get search %s for task %s: %w", result.SearchID, result.TaskID, err)
		}
	}

	if err := s.usecase.SaveResult(ctx, search, result); err != nil {
		switch {
		case errors.Is(err, apperror.ErrIncorrectTask):
			s.log.Warn("ignore unrelated result", "search_id", result.SearchID, "task_id", result.TaskID, "error", err)
			return nil

		default:
			return fmt.Errorf("save result for search %s, task %s: %w", result.SearchID, result.TaskID, err)
		}
	}

	return nil
}
