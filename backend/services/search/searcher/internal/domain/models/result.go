package models

import (
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
	"github.com/google/uuid"
)

type ResultErrorCode string

const (
	ResultErrorInvalidTask     ResultErrorCode = "invalid_task"
	ResultErrorUnauthorized    ResultErrorCode = "unauthorized"
	ResultErrorUnavailable     ResultErrorCode = "unavailable"
	ResultErrorSiteChanged     ResultErrorCode = "site_changed"
	ResultErrorUnsupportedSite ResultErrorCode = "unsupported_site"
	ResultErrorTimeout         ResultErrorCode = "timeout"
	ResultErrorInternal        ResultErrorCode = "internal_error"
)

// ResultError is a terminal error enclosed in a search result.
type ResultError struct {
	Code    ResultErrorCode
	Message string
	Details string
}

// Result is a terminal outcome of a search task.
type Result struct {
	TaskID     uuid.UUID
	SearchID   uuid.UUID
	SiteID     sites.ID
	PartNumber string
	Offers     []Offer
	Error      *ResultError
}
