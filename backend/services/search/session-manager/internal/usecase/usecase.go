package usecase

import (
	"context"
	"net/http"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/models"
	"github.com/google/uuid"
	"golang.org/x/sync/singleflight"
)

type Params struct {
	MaxAttempts int
	RetryPause  time.Duration
	LoginBudget time.Duration
}

type (
	cookiesStorage interface {
		Get(ctx context.Context, userID uuid.UUID, siteID sites.ID) (models.Cookies, bool, error)
		Set(ctx context.Context, userID uuid.UUID, siteID sites.ID, cookies models.Cookies) (models.Cookies, error)
		Delete(ctx context.Context, userID uuid.UUID, siteID sites.ID) error
	}

	parsersRegistry interface {
		Login(ctx context.Context, id sites.ID, username, password string) ([]*http.Cookie, error)
		Logout(ctx context.Context, id sites.ID, cookies []*http.Cookie) error
	}
)

type SessionsUseCase struct {
	cookiesStorage  cookiesStorage
	parsersRegistry parsersRegistry
	params          Params

	sf singleflight.Group
}

func NewSessionsUseCase(cookiesStorage cookiesStorage, parsersRegistry parsersRegistry, params Params) *SessionsUseCase {
	return &SessionsUseCase{
		cookiesStorage:  cookiesStorage,
		parsersRegistry: parsersRegistry,
		params:          params,
		sf:              singleflight.Group{},
	}
}
