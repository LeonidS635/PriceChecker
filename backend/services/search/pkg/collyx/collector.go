package collyx

import (
	"errors"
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

type htmlRequirement struct {
	selector string
	hits     int
}

// Collector wraps a Colly collector.
// It configures OnError automatically and returns the first error encountered by a request.
type Collector struct {
	c *colly.Collector

	failures  errSink
	errMapper ErrorMapper

	codesToSuppress []int
	requiredHTML    []*htmlRequirement
}

// NewCollector creates an isolated collector.
func NewCollector(options ...Option) *Collector {
	c := &Collector{
		c:        colly.NewCollector(),
		failures: errorsx.NewErrorSink(),
	}
	applyDefaults(c)
	applyOptions(c, options...)

	c.bindLifecycle()

	return c
}

func (c *Collector) bindLifecycle() {
	c.c.OnError(func(r *colly.Response, err error) {
		if r != nil && slices.Contains(c.codesToSuppress, r.StatusCode) {
			c.failures.Record(errSuppressed)
			return
		}

		if mapped := c.errMapper(r, err); mapped != nil {
			c.failures.Record(mapped)
		} else {
			c.failures.Record(errSuppressed)
		}
	})

	c.c.OnScraped(func(_ *colly.Response) {
		if c.failures.Err() != nil {
			return
		}

		for _, req := range c.requiredHTML {
			if req.hits == 0 {
				c.failures.Record(&ExtractionError{
					Path:  req.selector,
					Cause: errElementNotFound,
				})
			}
		}
	})
}

// --- Callbacks ---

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

// OnHTMLRequired registers a callback over an Extractor rooted at selector.
// The selector must match at least once per Request. Sticky extraction errors
// from the Extractor are recorded automatically (in addition to the callback's return).
func (c *Collector) OnHTMLRequired(selector string, callback func(x *Extractor) error) {
	req := &htmlRequirement{selector: selector}
	c.requiredHTML = append(c.requiredHTML, req)

	c.c.OnHTML(selector, func(e *colly.HTMLElement) {
		req.hits++

		x := Extract(e.DOM, selector)
		err := callback(x)

		c.failures.Record(x.Err())
		c.failures.Record(err)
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
	c.resetState()

	requestErr := c.c.Request(method, url, data, ctx, hdr)
	callbackErr := c.failures.Err()

	if callbackErr != nil {
		if errors.Is(callbackErr, errSuppressed) {
			return nil
		}
		return callbackErr
	}
	if requestErr != nil {
		return c.errMapper(nil, requestErr)
	}

	return nil
}

func (c *Collector) resetState() {
	c.failures.Reset()
	for _, req := range c.requiredHTML {
		req.hits = 0
	}
}
