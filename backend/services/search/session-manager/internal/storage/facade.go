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

const (
	cookiesTTL = time.Hour * 24
)

type storage interface {
	Get(ctx context.Context, key string) ([]byte, bool, error)
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	Delete(ctx context.Context, key string) error
	Clear(ctx context.Context) error
}

type StorageFacade struct {
	cache storage
}

func NewCookiesStorage() *StorageFacade {
	return &StorageFacade{
		cache: cache.NewCache(),
	}
}

func (s *StorageFacade) Get(ctx context.Context, userID uuid.UUID, siteID sites.ID) (models.Cookies, bool, error) {
	key := formKey(userID, siteID)
	rawCookies, ok, err := s.cache.Get(ctx, key)
	if err != nil || !ok {
		return nil, false, err
	}

	var cookiesDTO cookiesDTO
	if err := cookiesDTO.fromBytes(rawCookies); err != nil {
		return nil, false, err
	}
	return cookiesDTO.toModel(), true, nil
}

func (s *StorageFacade) Set(ctx context.Context, userID uuid.UUID, siteID sites.ID, cookies models.Cookies) error {
	var cookiesDTO cookiesDTO
	cookiesDTO.fromModel(cookies)
	rawCookies, err := cookiesDTO.toBytes()
	if err != nil {
		return err
	}

	ttl := cookiesTTL
	for _, c := range cookies {
		if !c.ExpiresAt.IsZero() {
			ttl = min(ttl, time.Until(c.ExpiresAt))
		}
	}
	if ttl <= 0 {
		return fmt.Errorf("cookies have no valid expiration time")
	}

	key := formKey(userID, siteID)
	return s.cache.Set(ctx, key, rawCookies, ttl)
}

func (s *StorageFacade) Delete(ctx context.Context, userID uuid.UUID, siteID sites.ID) error {
	key := formKey(userID, siteID)
	return s.cache.Delete(ctx, key)
}

func (s *StorageFacade) Clear(ctx context.Context, userID uuid.UUID) error {
	return s.cache.Clear(ctx)
}

func formKey(userID uuid.UUID, siteID sites.ID) string {
	return fmt.Sprintf("user:%s:site:%d", userID.String(), siteID)
}
