package usecase

import (
	"context"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/models"
	"github.com/google/uuid"
)

func (uc SessionsUseCase) setCookies(ctx context.Context, userID uuid.UUID, siteID sites.ID, cookies models.Cookies) error {
	return uc.cookiesStorage.Set(ctx, userID, siteID, cookies)
}

func (uc SessionsUseCase) getCookies(ctx context.Context, siteID sites.ID, username, password string) (models.Cookies, error) {
	rawCookies, err := uc.parsersRegistry.Login(ctx, siteID, username, password)
	if err != nil {
		return nil, err
	}

	var cookies models.Cookies
	cookies.FromHTTP(rawCookies)
	return cookies, nil
}

func (uc SessionsUseCase) refreshCookies(ctx context.Context, userID uuid.UUID, siteID sites.ID, username, password string) (models.Cookies, error) {
	oldCookies, ok, err := uc.cookiesStorage.Get(ctx, userID, siteID)
	if err != nil {
		return nil, err
	}
	if ok {
		// delete old cookies to explicitly log out
		if err := uc.deleteCookies(ctx, userID, siteID, oldCookies); err != nil {
			return nil, err
		}
	}

	// get new cookies
	newCookies, err := uc.getCookies(ctx, siteID, username, password)
	if err != nil {
		return nil, err
	}

	// save new cookies
	if err := uc.setCookies(ctx, userID, siteID, newCookies); err != nil {
		return nil, err
	}

	return newCookies, nil
}

func (uc SessionsUseCase) deleteCookies(ctx context.Context, userID uuid.UUID, siteID sites.ID, cookies models.Cookies) error {
	if err := uc.parsersRegistry.Logout(ctx, siteID, cookies.ToHTTP()); err != nil {
		return err
	}
	return uc.cookiesStorage.Delete(ctx, userID, siteID)
}
