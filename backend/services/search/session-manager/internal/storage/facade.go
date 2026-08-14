package storage

import (
	"context"
	"fmt"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/models"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/storage/cache"
	"github.com/google/uuid"
)

type Params struct {
	CookieTTL   time.Duration
	AuthFailTTL time.Duration
}

type storage interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
}

type StorageFacade struct {
	cache  storage
	params Params
}

func NewCookiesStorage(params Params) *StorageFacade {
	return &StorageFacade{
		cache:  cache.NewCache(),
		params: params,
	}
}

func (s *StorageFacade) Get(ctx context.Context, userID uuid.UUID, siteID sites.ID) (models.Cookies, bool, error) {
	key := formKey(userID, siteID)
	rawCookies, ok, err := s.cache.Get(ctx, key)
	if err != nil || !ok {
		return models.Cookies{}, false, err
	}

	var cookiesDTO cookiesDTO
	if err := cookiesDTO.fromBytes(rawCookies); err != nil {
		return models.Cookies{}, false, err
	}
	return cookiesDTO.toModel(), true, nil
}

func (s *StorageFacade) Set(ctx context.Context, userID uuid.UUID, siteID sites.ID, cookies models.Cookies) (models.Cookies, error) {
	sessionTTL := s.params.CookieTTL

	cookiesToSet := models.Cookies{
		Cookies:    make([]*models.Cookie, 0, len(cookies.Cookies)),
		Generation: models.NewGeneration(),
	}
	for _, c := range cookies.Cookies {
		if c.MaxAge >= 0 {
			cookiesToSet.Cookies = append(cookiesToSet.Cookies, c)
			if c.MaxAge != 0 {
				sessionTTL = min(sessionTTL, time.Duration(c.MaxAge)*time.Second)
			}
		}
	}
	if len(cookiesToSet.Cookies) == 0 {
		return models.Cookies{}, fmt.Errorf("all cookies have expired")
	}

	var cookiesDTO cookiesDTO
	cookiesDTO.fromModel(cookiesToSet)
	rawCookies, err := cookiesDTO.toBytes()
	if err != nil {
		return models.Cookies{}, err
	}

	key := formKey(userID, siteID)
	if err := s.cache.Set(ctx, key, rawCookies, sessionTTL); err != nil {
		return models.Cookies{}, err
	}
	return cookiesToSet, nil
}

func (s *StorageFacade) Delete(ctx context.Context, userID uuid.UUID, siteID sites.ID) error {
	key := formKey(userID, siteID)
	return s.cache.Delete(ctx, key)
}

func formKey(userID uuid.UUID, siteID sites.ID) string {
	return fmt.Sprintf("user:%s:site:%d", userID.String(), siteID)
}
