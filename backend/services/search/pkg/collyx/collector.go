package collyx

import (
	"io"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/errorsx"
	"github.com/gocolly/colly/v2"
)

type errSink interface {
	Record(err error)
	Err() error
	Reset()
}

// Collector wraps a Colly collector.
// It configures OnError automatically and returns the first error encountered by a request.
type Collector struct {
	c *colly.Collector

	failures  errSink
	errMapper ErrorMapper
	errCaught bool

	codesToIgnore []int
}

// NewCollector creates an isolated collector.
func NewCollector(options ...Option) *Collector {
	c := &Collector{
		c:        colly.NewCollector(),
		failures: errorsx.NewErrorSink(),
	}
	applyDefaults(c)
	applyOptions(c, options...)

	c.onError(c.errMapper)

	return c
}

// --- Callbacks ---

func (c *Collector) onError(errMapper ErrorMapper) {
	c.c.OnError(func(r *colly.Response, err error) {
		c.errCaught = true

		if r != nil && slices.Contains(c.codesToIgnore, r.StatusCode) {
			return
		}
		c.failures.Record(errMapper(r, err))
	})
}

func (c *Collector) OnResponse(callback func(response *colly.Response) error) {
	c.c.OnResponse(func(r *colly.Response) {
		c.failures.Record(callback(r))
	})
}

func (c *Collector) OnResponseHeaders(callback func(response *colly.Response) error) {
	c.c.OnResponseHeaders(func(r *colly.Response) {
		c.failures.Record(callback(r))
	})
}

func (c *Collector) OnHTML(selector string, callback func(e *colly.HTMLElement) error) {
	c.c.OnHTML(selector, func(e *colly.HTMLElement) {
		c.failures.Record(callback(e))
	})
}

// --- Cookies ---

func (c *Collector) Cookies(url string) []*http.Cookie {
	return c.c.Cookies(url)
}

func (c *Collector) SetCookies(url string, cookies []*http.Cookie) {
	c.c.SetCookies(url, cookies)
}

// --- Requests ---

func (c *Collector) Visit(url string, hdr http.Header) error {
	return c.Request(http.MethodGet, url, nil, nil, hdr)
}

func (c *Collector) Post(urls string, data map[string]string, hdr http.Header) error {
	body := make(url.Values)
	for k, v := range data {
		body.Set(k, v)
	}
	return c.Request(http.MethodPost, urls, strings.NewReader(body.Encode()), nil, hdr)
}

func (c *Collector) Request(method, url string, data io.Reader, ctx *colly.Context, hdr http.Header) error {
	// Reset state
	c.failures.Reset()
	c.errCaught = false

	rawErr := c.c.Request(method, url, data, ctx, hdr)

	if callbackErr := c.failures.Err(); c.errCaught || callbackErr != nil {
		return callbackErr
	}
	if rawErr != nil {
		return c.errMapper(nil, rawErr)
	}

	return nil
}
