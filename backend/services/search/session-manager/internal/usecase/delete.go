package usecase

import (
	"context"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/google/uuid"
)

func (uc SessionsUseCase) Delete(ctx context.Context, userID uuid.UUID, siteID sites.ID) error {
	return uc.cookiesStorage.Delete(ctx, userID, siteID)
}

func (uc SessionsUseCase) Clear(ctx context.Context, userID uuid.UUID) error {
	return uc.cookiesStorage.Clear(ctx, userID)
}
