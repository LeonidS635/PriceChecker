package aerobay

import (
	"context"
	"fmt"
	"net/http"

	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/parsers-registry/parsers/common"
	"github.com/gocolly/colly/v2"
)

func (AeroBay) Logout(ctx context.Context, cookies []*http.Cookie) error {
	c := colly.NewCollector(
		colly.AllowedDomains(domain),
		colly.UserAgent(common.UserAgent),
	)
	c.SetRequestTimeout(common.Timeout)
	c.SetCookies(logoutURL, cookies)

	// Set up error handling
	var logoutError error
	c.OnError(
		func(_ *colly.Response, err error) {
			logoutError = err
		},
	)

	// Visit logout URL
	if err := c.Visit(logoutURL); err != nil {
		return fmt.Errorf("failed to visit logout URL: %w", err)
	}
	if logoutError != nil {
		return fmt.Errorf("failed to visit logout URL: %w", logoutError)
	}
	return nil
}
