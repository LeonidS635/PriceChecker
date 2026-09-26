package aerobay

import (
	"net/http"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/collyx"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/resilience"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/parsers-registry/parsers/authtransport"
	"github.com/LeonidS635/PriceChecker/backend/services/search/session-manager/internal/parsers-registry/parsers/common"
)

type AeroBay struct {
	collectorOpts []collyx.Option
}

func New() AeroBay {
	return AeroBay{
		collectorOpts: []collyx.Option{
			collyx.WithAllowedRevisit(),
			collyx.WithAllowedDomains(domain),
			collyx.WithTransport(resilience.MustNewTransport(authtransport.LoginProfile, http.DefaultTransport)),
			collyx.WithErrorMapper(common.MapError),
		},
	}
}
