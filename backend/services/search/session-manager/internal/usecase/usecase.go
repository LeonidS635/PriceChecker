package usecase

import (
	"context"
	"net/http"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/models"
	"github.com/google/uuid"
)

type (
	cookiesStorage interface {
		Get(ctx context.Context, userID uuid.UUID, siteID sites.ID) (models.Cookies, bool, error)
		Set(ctx context.Context, userID uuid.UUID, siteID sites.ID, cookies models.Cookies) error
		Delete(ctx context.Context, userID uuid.UUID, siteID sites.ID) error
		Clear(ctx context.Context, userID uuid.UUID) error
	}

	parsersRegistry interface {
		Login(ctx context.Context, id sites.ID, username, password string) ([]*http.Cookie, error)
		Logout(ctx context.Context, id sites.ID, cookies []*http.Cookie) error
	}
)

type SessionsUseCase struct {
	cookiesStorage  cookiesStorage
	parsersRegistry parsersRegistry
}

func NewSessionsUseCase(cookiesStorage cookiesStorage, parsersRegistry parsersRegistry) SessionsUseCase {
	return SessionsUseCase{
		cookiesStorage:  cookiesStorage,
		parsersRegistry: parsersRegistry,
	}
}
