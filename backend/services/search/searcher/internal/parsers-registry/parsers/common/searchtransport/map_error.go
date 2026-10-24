package searchtransport

import (
	"context"
	"errors"
	"net/http"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/reserr"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/apperror"
	"github.com/gocolly/colly/v2"
)

// MapError translates HTTP and transport failures into searcher-owned errors.
func MapError(resp *colly.Response, err error) error {
	if appErr, ok := errors.AsType[*apperror.Error](err); ok {
		return appErr
	}

	switch {
	case errors.Is(err, reserr.ErrCircuitBreakerOpen),
		errors.Is(err, reserr.ErrRetryBudgetExceeded):
		return &apperror.Error{
			Kind:  apperror.ErrUnavailable,
			Cause: err,
		}
	case errors.Is(err, context.Canceled),
		errors.Is(err, context.DeadlineExceeded):
		return err
	}

	if resp != nil && resp.StatusCode != 0 {
		switch {
		case resp.StatusCode == http.StatusUnauthorized,
			resp.StatusCode == http.StatusForbidden:
			return &apperror.Error{
				Kind:       apperror.ErrUnauthorized,
				StatusCode: resp.StatusCode,
				Cause:      err,
			}
		case resp.StatusCode == http.StatusTooManyRequests, resp.StatusCode >= 500:
			return &apperror.Error{
				Kind:       apperror.ErrUnavailable,
				StatusCode: resp.StatusCode,
				Cause:      err,
			}
		case resp.StatusCode < 200 || resp.StatusCode >= 400:
			return &apperror.Error{
				Kind:       apperror.ErrUnexpectedStatusCode,
				StatusCode: resp.StatusCode,
				Cause:      err,
			}
		}
	}

	if err != nil {
		if reserr.IsTransportFailure(err) {
			return &apperror.Error{
				Kind:  apperror.ErrUnavailable,
				Cause: err,
			}
		}
		return &apperror.Error{
			Kind:  apperror.ErrInternal,
			Cause: err,
		}
	}

	return nil
}
