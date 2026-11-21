package middleware

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"math"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/internal/middleware/configs"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience/reserr"
)

type RetryTransport struct {
	next http.RoundTripper
	cfg  configs.Retry
}

func NewRetryTransport(next http.RoundTripper, cfg configs.Retry) *RetryTransport {
	return &RetryTransport{
		next: next,
		cfg:  cfg,
	}
}

type cancelOnCloseBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *cancelOnCloseBody) Close() error {
	defer b.cancel()
	return b.ReadCloser.Close()
}

func (t *RetryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	if t.cfg.TotalTimeout == 0 {
		return t.roundTrip(req)
	}

	ctx, cancel := context.WithTimeoutCause(req.Context(), t.cfg.TotalTimeout, reserr.ErrRetryBudgetExceeded)

	resp, err := t.roundTrip(req.WithContext(ctx))
	if err != nil || resp.Body == nil || resp.Body == http.NoBody {
		cancel()
		return resp, err
	}

	// The caller still needs the request context while reading the response.
	resp.Body = &cancelOnCloseBody{ReadCloser: resp.Body, cancel: cancel}
	return resp, nil
}

func (t *RetryTransport) roundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()

	if err := ensureGetBody(req); err != nil {
		return nil, err
	}

	maxAttempts := t.cfg.MaxRetries + 1
	for attempt := 1; ; attempt++ {
		if err := rewindBody(req); err != nil {
			return nil, err
		}

		resp, err := t.next.RoundTrip(req)
		if err != nil {
			if cause := context.Cause(ctx); cause != nil {
				return resp, cause
			}
		}

		if attempt == maxAttempts || !t.cfg.ShouldRetry(resp, err) {
			return resp, err
		}

		var retryAfter time.Duration
		if resp != nil {
			if t.cfg.RespectRetryAfter {
				retryAfter = parseRetryAfter(resp.Header.Get("Retry-After"))
			}
			drainAndClose(resp.Body)
		}

		delay := t.backoff(attempt, retryAfter)
		timer := time.NewTimer(delay)

		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, context.Cause(ctx)
		case <-timer.C:
		}
	}
}

func (t *RetryTransport) backoff(attempt int, retryAfter time.Duration) time.Duration {
	if t.cfg.RespectRetryAfter && retryAfter > 0 {
		return min(retryAfter, t.cfg.MaxDelay)
	}

	exp := float64(t.cfg.BaseDelay) * math.Pow(2, float64(attempt))
	if exp > float64(t.cfg.MaxDelay) {
		exp = float64(t.cfg.MaxDelay)
	}

	delay := time.Duration(exp)
	if t.cfg.JitterFrac > 0 {
		j := t.cfg.JitterFrac
		factor := 1 - j + rand.Float64()*(2*j)
		delay = time.Duration(float64(delay) * factor)
	}
	if delay < 0 {
		delay = 0
	}

	return delay
}

func ensureGetBody(req *http.Request) error {
	if req.GetBody != nil || req.Body == nil || req.Body == http.NoBody {
		return nil
	}

	body, err := io.ReadAll(req.Body)
	_ = req.Body.Close()
	if err != nil {
		return err
	}

	req.ContentLength = int64(len(body))
	req.GetBody = func() (io.ReadCloser, error) {
		return io.NopCloser(bytes.NewReader(body)), nil
	}
	req.Body, _ = req.GetBody()

	return nil
}

func rewindBody(req *http.Request) error {
	if req.GetBody == nil {
		return nil
	}

	body, err := req.GetBody()
	if err != nil {
		return err
	}
	req.Body = body

	return nil
}

func drainAndClose(body io.ReadCloser) {
	if body == nil {
		return
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(body, 8<<10))
	_ = body.Close()
}

func parseRetryAfter(v string) time.Duration {
	if v == "" {
		return 0
	}

	if secs, err := strconv.Atoi(v); err == nil {
		if secs < 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}

	if t, err := httpParseTime(v); err == nil {
		return max(time.Until(t), 0)
	}
	return 0
}

func httpParseTime(v string) (time.Time, error) {
	formats := []string{
		time.RFC1123,
		time.RFC1123Z,
		time.RFC850,
		time.ANSIC,
	}
	for _, f := range formats {
		t, err := time.Parse(f, v)
		if err == nil {
			return t, nil
		}
	}

	return time.Time{}, fmt.Errorf("invalid HTTP time format: %q", v)
}
