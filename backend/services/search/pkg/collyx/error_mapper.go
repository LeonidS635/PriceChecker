package collyx

import (
	"github.com/gocolly/colly/v2"
)

// ErrorMapper maps transport and HTTP failures to domain errors.
// Returning nil suppresses the failure.
type ErrorMapper func(resp *colly.Response, err error) error

// DefaultErrorMapper returns the original error unchanged.
var DefaultErrorMapper = func(_ *colly.Response, err error) error {
	return err
}
