package usecase

import (
	"context"
	"errors"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
	"github.com/google/uuid"
)

type SearchInput struct {
	UserID     uuid.UUID
	SiteID     sites.ID
	PartNumber string
}

// Search executes a single search task with limited auth retry.
func (uc *SearchUseCase) Search(ctx context.Context, input SearchInput) ([]models.Offer, error) {
	if err := uc.validateSearchInput(input); err != nil {
		return nil, err
	}

	if uc.cfg.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, uc.cfg.Timeout)
		defer cancel()
	}

	var invalidGeneration int64
	for range uc.cfg.MaxAttempts {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return nil, ctxErr
		}

		session, err := uc.sessions.Ensure(ctx, input.UserID, uc.cfg.SiteID, invalidGeneration)
		if err != nil {
			return nil, err
		}
		if session == nil {
			return nil, &apperror.Error{
				Kind:      apperror.ErrUnavailable,
				Operation: apperror.OperationEnsureSession,
				SiteID:    uc.cfg.SiteID,
				Cause:     errors.New("session provider returned nil session"),
			}
		}

		offers, err := uc.parser.Search(ctx, session.Cookies.ToHTTP(), input.PartNumber)
		if err != nil {
			if errors.Is(err, apperror.ErrUnauthorized) {
				invalidGeneration = session.Generation
				continue
			}
			return nil, err
		}

		return offers, nil
	}

	return nil, &apperror.Error{
		Kind:      apperror.ErrUnauthorized,
		Operation: apperror.OperationSearch,
		SiteID:    uc.cfg.SiteID,
		Cause:     errors.New("search attempts exhausted without a result"),
	}
}

func (uc *SearchUseCase) validateSearchInput(input SearchInput) error {
	var cause error

	if input.SiteID != uc.cfg.SiteID {
		cause = errors.New("site_id does not match worker site_id")
	}
	if input.PartNumber == "" {
		cause = errors.New("part_number is required")
	}
	if input.UserID == uuid.Nil {
		cause = errors.New("user_id is required")
	}

	if cause != nil {
		return &apperror.Error{
			Kind:      apperror.ErrInvalidTask,
			Operation: apperror.OperationSearch,
			SiteID:    uc.cfg.SiteID,
			Cause:     cause,
		}
	}

	return nil
}
