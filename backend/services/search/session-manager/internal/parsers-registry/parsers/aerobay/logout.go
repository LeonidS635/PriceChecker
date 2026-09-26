package aerobay

import (
	"context"
	"net/http"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/collyx"
)

func (a AeroBay) Logout(ctx context.Context, cookies []*http.Cookie) error {
	c := collyx.NewCollector(append(a.collectorOpts, collyx.WithContext(ctx))...)
	c.SetCookies(logoutURL, cookies)

	return c.Visit(logoutURL, nil)
}
