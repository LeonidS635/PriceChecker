package models

import (
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/google/uuid"
)

type Session struct {
	UserID  uuid.UUID
	SiteID  sites.ID
	Cookies []*Cookie
}
