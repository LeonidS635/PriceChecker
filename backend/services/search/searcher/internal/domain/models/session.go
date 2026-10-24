package models

import (
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/google/uuid"
)

// Session is an auth session obtained from session-manager.
type Session struct {
	UserID     uuid.UUID
	SiteID     sites.ID
	Cookies    Cookies
	Generation int64
}
