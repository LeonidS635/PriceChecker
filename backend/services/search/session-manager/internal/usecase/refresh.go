package usecase

import (
	"context"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/models"
	"github.com/google/uuid"
)

func (uc SessionsUseCase) Refresh(ctx context.Context, userID uuid.UUID, siteID sites.ID, username, password string) (*models.Session, error) {
	cookies, err := uc.refreshCookies(ctx, userID, siteID, username, password)
	if err != nil {
		return nil, err
	}
	return &models.Session{UserID: userID, SiteID: siteID, Cookies: cookies}, nil
}
