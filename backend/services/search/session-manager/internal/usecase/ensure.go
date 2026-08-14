package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/models"
	"github.com/google/uuid"
)

type EnsureSessionInput struct {
	UserID                   uuid.UUID
	SiteID                   sites.ID
	Username                 string
	Password                 string
	ForceRefresh             bool
	InvalidCookiesGeneration int64
}

func (uc *SessionsUseCase) Ensure(ctx context.Context, input EnsureSessionInput) (*models.Session, error) {
	// Try to get cookies from cache if not forced to refresh
	if !input.ForceRefresh {
		cookies, ok, err := uc.cookiesStorage.Get(ctx, input.UserID, input.SiteID)
		if err != nil {
			return nil, err
		}
		if ok {
			return &models.Session{
				UserID:  input.UserID,
				SiteID:  input.SiteID,
				Cookies: cookies,
			}, nil
		}
	}

	// If cookies not found or forced to refresh, refresh cookies
	var (
		cookies models.Cookies
		err     error
	)
	for attempt := 0; attempt < uc.params.MaxAttempts; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(uc.params.RetryPause):
			}
		}

		cookies, err = uc.refreshCookies(ctx, input)
		if err != nil {
			return nil, err
		}
		if cookies.Generation.After(models.GenerationFromInt64(input.InvalidCookiesGeneration)) {
			return &models.Session{
				UserID:  input.UserID,
				SiteID:  input.SiteID,
				Cookies: cookies,
			}, nil
		}
	}
	return nil, fmt.Errorf("failed to refresh cookies after %d attempts", uc.params.MaxAttempts)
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
		if ok && cachedCookies.Generation.After(models.GenerationFromInt64(input.InvalidCookiesGeneration)) {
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
			if err := uc.parsersRegistry.Logout(ctx, input.SiteID, rawCookies); err != nil {
				// TODO: log error
			}
			return models.Cookies{}, err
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
