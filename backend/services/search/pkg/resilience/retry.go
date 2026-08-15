package resilience

import (
	"bytes"
	"context"
	"io"
	"math"
	"math/rand"
	"net/http"
	"time"
)

type retryTransport struct {
	next   http.RoundTripper
	policy RetryPolicy
}

func newRetryTransport(next http.RoundTripper, p RetryPolicy) *retryTransport {
	return &retryTransport{next: next, policy: p}
}

func (t *retryTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	ctx := req.Context()
	if t.policy.TotalTimeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, t.policy.TotalTimeout)
		defer cancel()
		req = req.WithContext(ctx)
	}

	if err := ensureGetBody(req); err != nil {
		return nil, &StatusError{Class: Client4xx, Err: err}
	}

	var lastErr error
	maxAttempts := t.policy.MaxRetries + 1

	for attempt := range maxAttempts {
		if attempt > 0 {
			if err := rewindBody(req); err != nil {
				return nil, &StatusError{Class: Transient, Err: err}
			}
		}

		resp, err := t.next.RoundTrip(req)
		class := Classify(resp, err, t.policy.RetryOn)

		if class == OK {
			return resp, nil
		}

		se := statusErrorFrom(resp, err, class)
		if err == nil && resp != nil {
			drainAndClose(resp.Body)
			resp = nil
		}
		lastErr = se

		if attempt == maxAttempts-1 || !se.Retryable() {
			return nil, se
		}

		delay := t.backoff(attempt, se.RetryAfter)

		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return nil, &StatusError{Class: Transient, Err: ctx.Err()}
		case <-timer.C:
		}
	}
	return nil, lastErr
}

func (t *retryTransport) backoff(attempt int, retryAfter time.Duration) time.Duration {
	if t.policy.RespectRetryAfter && retryAfter > 0 {
		return min(retryAfter, t.policy.MaxDelay)
	}
	exp := float64(t.policy.BaseDelay) * math.Pow(2, float64(attempt))
	if exp > float64(t.policy.MaxDelay) {
		exp = float64(t.policy.MaxDelay)
	}
	delay := time.Duration(exp)
	if t.policy.JitterFrac > 0 {
		j := t.policy.JitterFrac
		factor := 1 - j + rand.Float64()*(2*j)
		delay = time.Duration(float64(delay) * factor)
	}
	if delay < 0 {
		delay = 0
	}
	return delay
}

func ensureGetBody(req *http.Request) error {
	if req.Body == nil || req.Body == http.NoBody {
		return nil
	}
	if req.GetBody != nil {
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
