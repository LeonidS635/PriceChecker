package dasi

import (
	"github.com/LeonidS635/PriceChecker/backend/internal/dto"
)

type loginSharedState struct {
	sessionURL string
	err        error
}

type searchSharedState struct {
	offers []dto.Offer
	err    error

	requestedPN string
}

func (s *searchSharedState) reset() {
	s.offers = []dto.Offer{}
	s.err = nil

	s.requestedPN = ""
}
