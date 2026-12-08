package usecase

import (
	"context"
	"fmt"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain/apperror"
)

func (u *UseCase) SaveResult(ctx context.Context, search domain.Search, result domain.Result) error {
	if result.SearchID != search.ID {
		return fmt.Errorf("save result: %w: result search %s does not match search %s", apperror.ErrIncorrectTask, result.SearchID, search.ID)
	}

	if !search.HasTask(result.TaskID) {
		return fmt.Errorf("save result: %w: task %s does not belong to search %s", apperror.ErrIncorrectTask, result.TaskID, search.ID)
	}

	if err := u.store.AppendResult(ctx, result); err != nil {
		return fmt.Errorf("save result: %w", err)
	}

	return nil
}

func (u *UseCase) ReadResults(ctx context.Context, search domain.Search, after *domain.ResultPosition) ([]domain.ResultRecord, error) {
	return u.store.ReadResults(ctx, search.ID, after)
}
