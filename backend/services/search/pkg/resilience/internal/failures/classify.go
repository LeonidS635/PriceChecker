package failures

import (
	"context"
	"errors"
	"io"
	"net"
	"net/http"
	"syscall"

	"github.com/sony/gobreaker/v2"
)

func Classify(resp *http.Response, err error) ErrType {
	if err != nil {
		switch {
		case errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded):
			return ErrTypeOther
		case errors.Is(err, gobreaker.ErrOpenState) || errors.Is(err, gobreaker.ErrTooManyRequests):
			return ErrTypeCircuitBreakerOpen
		case isUnavailableNet(err):
			return ErrTypeUnavailable
		default:
			return ErrTypeOther
		}
	}
	if resp == nil {
		return ErrTypeUnavailable
	}

	code := resp.StatusCode
	switch {
	case code >= 200 && code < 400:
		return ErrTypeNoError
	case code == http.StatusUnauthorized:
		return ErrTypeAuth
	case code == http.StatusForbidden:
		return ErrTypeForbidden
	case code == http.StatusTooManyRequests:
		return ErrTypeRateLimited
	case code >= 400 && code < 500:
		return ErrTypeClient4xx
	case code >= 500 && code < 600:
		return ErrTypeUnavailable
	default:
		return ErrTypeOther
	}
}

// isUnavailableNet reports transient network failures.
func isUnavailableNet(err error) bool {
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	var errno syscall.Errno
	if errors.As(err, &errno) {
		switch errno {
		case syscall.ECONNRESET,
			syscall.ECONNREFUSED,
			syscall.EPIPE,
			syscall.ETIMEDOUT,
			syscall.ENETUNREACH,
			syscall.EHOSTUNREACH:
			return true
		}
	}
	var opErr *net.OpError
	return errors.As(err, &opErr)
}
