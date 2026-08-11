package aerobay

import (
	"context"
	"fmt"
	"net/http"

	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/parsers-registry/parsers/common"
	"github.com/gocolly/colly/v2"
)

func (AeroBay) Login(ctx context.Context, username, password string) ([]*http.Cookie, error) {
	tokenC := colly.NewCollector(
		colly.AllowedDomains(domain),
		colly.UserAgent(common.UserAgent),
	)
	tokenC.SetRequestTimeout(common.Timeout)
	loginC := tokenC.Clone()

	var csrfToken string
	var loginError error

	// Set up HTML parsing for CSRF token
	tokenC.OnHTML(
		"input[name=\"_csrf\"]", func(e *colly.HTMLElement) {
			csrfToken = e.Attr("value")
		},
	)
	tokenC.OnError(
		func(_ *colly.Response, err error) {
			loginError = err
		},
	)

	// Visit base URL to get CSRF token
	if err := tokenC.Visit(baseURL); err != nil {
		return nil, fmt.Errorf("failed to visit base URL: %w", err)
	}
	if loginError != nil {
		return nil, fmt.Errorf("failed to visit base URL: %w", loginError)
	}
	if csrfToken == "" {
		return nil, fmt.Errorf("csrf token not found")
	}

	// Set up login success detection
	var loginSuccess bool
	loginC.OnResponseHeaders(
		func(r *colly.Response) {
			if r.Request.URL.String() == meURL {
				loginSuccess = true
			}
		},
	)
	loginC.OnError(
		func(_ *colly.Response, err error) {
			loginError = err
		},
	)

	// Send login request
	if err := loginC.Post(loginURL, map[string]string{
		"_csrf":    csrfToken,
		"userName": username,
		"password": password,
	}); err != nil {
		return nil, fmt.Errorf("failed to post login request: %w", err)
	}
	if loginError != nil {
		return nil, fmt.Errorf("failed to post login request: %w", loginError)
	}
	if !loginSuccess {
		return nil, fmt.Errorf("incorrect username and/or password")
	}

	return loginC.Cookies(baseURL), nil
}
