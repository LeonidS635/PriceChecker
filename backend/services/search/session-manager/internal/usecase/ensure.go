package usecase

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/google/uuid"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/models"
)

type EnsureSessionInput struct {
	UserID                   uuid.UUID
	SiteID                   sites.ID
	Username                 string
	Password                 string
	InvalidCookiesGeneration models.Generation
}

func (uc *SessionsUseCase) Ensure(ctx context.Context, input EnsureSessionInput) (*models.Session, error) {
	if err := validateEnsureSessionInput(input); err != nil {
		return nil, err
	}

	cookies, ok, err := uc.cookiesStorage.Get(ctx, input.UserID, input.SiteID)
	if err != nil {
		return nil, err
	}
	if ok && cookies.Generation.After(input.InvalidCookiesGeneration) {
		return &models.Session{
			UserID:  input.UserID,
			SiteID:  input.SiteID,
			Cookies: cookies,
		}, nil
	}

	// Refresh requires credentials; empty ones mean the caller/credentials-keeper failed.
	if err := validateEnsureCredentials(input); err != nil {
		return nil, err
	}

	// If cookies not found or outdated, refresh
	for range uc.params.MaxAttempts {
		cookies, err = uc.refreshCookies(ctx, input)
		if err != nil {
			return nil, err
		}
		if cookies.Generation.After(input.InvalidCookiesGeneration) {
			return &models.Session{
				UserID:  input.UserID,
				SiteID:  input.SiteID,
				Cookies: cookies,
			}, nil
		}
	}

	return nil, &apperror.Error{
		Kind:      apperror.ErrInternal,
		Operation: apperror.OperationEnsure,
		SiteID:    input.SiteID,
		Cause:     fmt.Errorf("failed to refresh cookies after %d attempts", uc.params.MaxAttempts),
	}
}

func (uc *SessionsUseCase) refreshCookies(ctx context.Context, input EnsureSessionInput) (models.Cookies, error) {
	key := fmt.Sprintf("%s:%d", input.UserID.String(), input.SiteID)
	resCh := uc.sf.DoChan(key, func() (any, error) {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), uc.params.LoginBudget)
		defer cancel()

		cachedCookies, ok, err := uc.cookiesStorage.Get(ctx, input.UserID, input.SiteID)
		if err != nil {
			return models.Cookies{}, err
		}
		if ok && cachedCookies.Generation.After(input.InvalidCookiesGeneration) {
			return cachedCookies, nil
		}

		rawCookies, err := uc.parsersRegistry.Login(ctx, input.SiteID, input.Username, input.Password)
		if err != nil {
			return models.Cookies{}, err
		}

		var newCookies models.Cookies
		newCookies.FromHTTP(rawCookies)

		setCookies, err := uc.cookiesStorage.Set(ctx, input.UserID, input.SiteID, newCookies)
		if err != nil {
			if logoutErr := uc.parsersRegistry.Logout(ctx, input.SiteID, rawCookies); logoutErr != nil {
				slog.Error("rollback logout after failed cookie save",
					"site_id", input.SiteID, "save_err", err, "logout_err", logoutErr)
			}
			return models.Cookies{}, err
		}

		// TODO: ПОДУМАТЬ НАД ЭТИМ
		// ВОЗМОЖНО ЛОГАУТ ИСПОРТИТ НОВУЮ СЕССИЮ
		if ok && len(cachedCookies.Cookies) > 0 {
			if logoutErr := uc.parsersRegistry.Logout(ctx, input.SiteID, cachedCookies.ToHTTP()); logoutErr != nil {
				slog.Warn("previous session logout failed", "site_id", input.SiteID, "err", logoutErr)
			}
		}

		return setCookies, nil
	})

	select {
	case <-ctx.Done():
		return models.Cookies{}, ctx.Err()
	case res := <-resCh:
		if res.Err != nil {
			return models.Cookies{}, res.Err
		}
		return res.Val.(models.Cookies), nil
	}
}

func validateEnsureSessionInput(input EnsureSessionInput) error {
	var cause error

	if input.UserID == uuid.Nil {
		cause = errors.New("user_id is required")
	}
	if !input.InvalidCookiesGeneration.IsValid() {
		cause = errors.New("invalid_cookies_generation must not be negative")
	}

	return invalidEnsureArgument(input.SiteID, cause)
}

func validateEnsureCredentials(input EnsureSessionInput) error {
	var cause error

	if input.Username == "" {
		cause = errors.New("username is required")
	}
	if input.Password == "" {
		cause = errors.New("password is required")
	}

	return invalidEnsureArgument(input.SiteID, cause)
}

func invalidEnsureArgument(siteID sites.ID, cause error) error {
	if cause == nil {
		return nil
	}

	return &apperror.Error{
		Kind:      apperror.ErrInvalidArgument,
		Operation: apperror.OperationEnsure,
		SiteID:    siteID,
		Cause:     cause,
	}
}
