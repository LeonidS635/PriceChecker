package parsersregistry

import (
	"context"
	"errors"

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

	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		appErr.SiteID = siteID
		appErr.Operation = operation
		return appErr
	}

	return &apperror.Error{
		Kind:      apperror.ErrInternal,
		SiteID:    siteID,
		Operation: operation,
		Cause:     err,
	}
}
