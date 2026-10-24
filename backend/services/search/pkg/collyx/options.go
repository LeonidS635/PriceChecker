package collyx

import (
	"context"
	"net/http"
	"time"
)

func applyDefaults(c *Collector) {
	c.c.UserAgent = DefaultUserAgent
	c.c.SetRequestTimeout(DefaultTimeout)

	c.errMapper = DefaultErrorMapper
}

func applyOptions(c *Collector, options ...Option) {
	for _, option := range options {
		option(c)
	}
}

// Option configures a Collector.
type Option func(*Collector)

// WithAllowedRevisit allows revisiting the same URL.
func WithAllowedRevisit() Option {
	return func(c *Collector) {
		c.c.AllowURLRevisit = true
	}
}

// WithAllowedDomains restricts requests to the given domains.
func WithAllowedDomains(domains ...string) Option {
	return func(c *Collector) {
		c.c.AllowedDomains = domains
	}
}

// WithUserAgent sets the User-Agent header.
func WithUserAgent(userAgent string) Option {
	return func(c *Collector) {
		c.c.UserAgent = userAgent
	}
}

// WithContext sets the request context.
func WithContext(ctx context.Context) Option {
	return func(c *Collector) {
		c.c.Context = ctx
	}
}

// WithTransport sets the HTTP transport.
func WithTransport(transport http.RoundTripper) Option {
	return func(c *Collector) {
		c.c.WithTransport(transport)
	}
}

// WithTimeout sets the request timeout.
func WithTimeout(timeout time.Duration) Option {
	return func(c *Collector) {
		c.c.SetRequestTimeout(timeout)
	}
}

// WithErrorMapper sets the error mapper.
func WithErrorMapper(errMapper ErrorMapper) Option {
	return func(c *Collector) {
		c.errMapper = errMapper
	}
}

// WithSuppressStatusCode treats the given HTTP status as a non-error.
func WithSuppressStatusCode(code int) Option {
	return func(c *Collector) {
		c.codesToSuppress = append(c.codesToSuppress, code)
	}
}
