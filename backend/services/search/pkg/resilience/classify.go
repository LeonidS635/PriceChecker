package resilience

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"
)

// Class categorizes an HTTP outcome for retry / breaker / caller decisions.
type Class int

const (
	OK Class = iota
	Transient
	Auth
	Blocked
	Client4xx
)

func (c Class) String() string {
	switch c {
	case OK:
		return "ok"
	case Transient:
		return "transient"
	case Auth:
		return "auth"
	case Blocked:
		return "blocked"
	case Client4xx:
		return "client4xx"
	default:
		return "unknown"
	}
}

// StatusError is a classified HTTP / transport failure.
type StatusError struct {
	Code        int
	Class       Class
	RetryAfter  time.Duration
	BodyPreview string
	Err         error
}

func (e *StatusError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Code > 0 {
		return fmt.Sprintf("http %d (%s): %s", e.Code, e.Class, e.message())
	}
	return fmt.Sprintf("http transport (%s): %s", e.Class, e.message())
}

func (e *StatusError) message() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	if e.BodyPreview != "" {
		return e.BodyPreview
	}
	return http.StatusText(e.Code)
}

func (e *StatusError) Unwrap() error { return e.Err }

// Retryable reports whether the error class is safe to retry.
func (e *StatusError) Retryable() bool {
	return e != nil && (e.Class == Transient || e.Class == Blocked)
}

// IsAuth reports whether the error is an authentication failure.
func IsAuth(err error) bool {
	var se *StatusError
	return errors.As(err, &se) && se.Class == Auth
}

// IsBlocked reports whether the error is a soft ban / rate limit / open breaker.
func IsBlocked(err error) bool {
	var se *StatusError
	return errors.As(err, &se) && se.Class == Blocked
}

// IsTransient reports whether the error is a temporary server/network failure.
func IsTransient(err error) bool {
	var se *StatusError
	return errors.As(err, &se) && se.Class == Transient
}

// Classify maps a RoundTrip result to a Class.
func Classify(resp *http.Response, err error, retryOn []int) Class {
	if err != nil {
		var se *StatusError
		if errors.As(err, &se) {
			return se.Class
		}
		if isTimeoutOrTemporary(err) {
			return Transient
		}
		return Transient
	}
	if resp == nil {
		return Transient
	}
	code := resp.StatusCode
	if code >= 200 && code < 400 {
		return OK
	}
	if code == http.StatusTooManyRequests {
		return Blocked
	}
	if containsStatus(retryOn, code) || isDefaultTransient(code) {
		return Transient
	}
	switch code {
	case http.StatusUnauthorized:
		return Auth
	case http.StatusForbidden:
		if looksLikeAntiBotHeaders(resp) {
			return Blocked
		}
		return Auth
	default:
		if code >= 400 && code < 500 {
			return Client4xx
		}
		if code >= 500 {
			return Transient
		}
		return OK
	}
}

func isDefaultTransient(code int) bool {
	switch code {
	case 408, 425, 429, 500, 502, 503, 504:
		return true
	default:
		return false
	}
}

func containsStatus(codes []int, code int) bool {
	for _, c := range codes {
		if c == code {
			return true
		}
	}
	return false
}

func isTimeoutOrTemporary(err error) bool {
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "broken pipe") ||
		strings.Contains(msg, "connection refused")
}

func looksLikeAntiBotHeaders(resp *http.Response) bool {
	if resp == nil {
		return false
	}
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	server := strings.ToLower(resp.Header.Get("Server"))
	if strings.Contains(server, "cloudflare") || strings.Contains(server, "akamai") {
		return true
	}
	if strings.Contains(ct, "captcha") {
		return true
	}
	if resp.Header.Get("cf-ray") != "" || resp.Header.Get("CF-Mitigated") != "" {
		return true
	}
	return false
}

func statusErrorFrom(resp *http.Response, err error, class Class) *StatusError {
	se := &StatusError{
		Class: class,
		Err:   err,
	}
	if resp != nil {
		se.Code = resp.StatusCode
		se.RetryAfter = parseRetryAfter(resp.Header.Get("Retry-After"))
	}
	return se
}
