package aerobay

import (
	"context"
	"net/http"

	"github.com/gocolly/colly/v2"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/collyx"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/domain/apperror"
)

func (a AeroBay) Login(ctx context.Context, username, password string) ([]*http.Cookie, error) {
	session := collyx.NewCollectorSession(append(a.collectorOpts, collyx.WithContext(ctx))...)

	tokenC := session.NewCollector()
	loginC := session.NewCollector()

	// Set up HTML parsing for CSRF token
	var csrfToken string
	tokenC.OnHTMLRequired("input[name=\"_csrf\"]", func(x *collyx.Extractor) error {
		csrfToken = x.Attr("", "value")
		return nil
	})

	// Visit base URL to get CSRF token
	if err := tokenC.Visit(baseURL, nil); err != nil {
		return nil, err
	}

	// Set up login success detection
	loginC.OnResponseHeaders(
		func(r *colly.Response) error {
			if r.Request.URL.String() != meURL {
				return &apperror.Error{
					Kind: apperror.ErrInvalidCredentials,
				}
			}
			return nil
		},
	)

	// Send login request
	if err := loginC.Post(loginURL, map[string]string{
		"_csrf":    csrfToken,
		"userName": username,
		"password": password,
	}, nil); err != nil {
		return nil, err
	}

	return loginC.Cookies(baseURL), nil
}
