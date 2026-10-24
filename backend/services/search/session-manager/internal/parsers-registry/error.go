package parsersregistry

import (
	"context"
	"errors"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/collyx"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/apperror"
)

func normalizeError(siteID sites.ID, operation apperror.Operation, err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	if appErr, ok := errors.AsType[*apperror.Error](err); ok {
		appErr.SiteID = siteID
		appErr.Operation = operation
		return appErr
	}

	if extErr, ok := errors.AsType[*collyx.ExtractionError](err); ok {
		return &apperror.Error{
			Kind:      apperror.ErrSiteChanged,
			SiteID:    siteID,
			Operation: operation,
			Cause:     extErr,
		}
	}

	return &apperror.Error{
		Kind:      apperror.ErrInternal,
		SiteID:    siteID,
		Operation: operation,
		Cause:     err,
	}
}
