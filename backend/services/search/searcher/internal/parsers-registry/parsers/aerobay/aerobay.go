package aerobay

import (
	"net/http"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/collyx"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/parsers-registry/parsers/common/searchtransport"
)

type AeroBay struct {
	collectorOpts []collyx.Option
}

func New() AeroBay {
	return AeroBay{
		collectorOpts: []collyx.Option{
			collyx.WithAllowedRevisit(),
			collyx.WithAllowedDomains(domain),
			collyx.WithTransport(resilience.MustNewTransport(searchtransport.Profile, http.DefaultTransport)),
			collyx.WithErrorMapper(searchtransport.MapError),
			collyx.WithSuppressStatusCode(404),
		},
	}
}
