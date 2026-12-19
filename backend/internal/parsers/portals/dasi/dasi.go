package dasi

import (
	"net/http"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/internal/parsers"
	"github.com/gocolly/colly/v2"
)

// Login and Search can run on different parsers in the single DASI pool.
var poolCSRFToken string

type apexRequest[T any] struct {
	Namespace      string `json:"namespace"`
	Classname      string `json:"classname"`
	Method         string `json:"method"`
	IsContinuation bool   `json:"isContinuation"`
	Params         T      `json:"params"`
	Cacheable      bool   `json:"cacheable"`
}

type Dasi struct {
	sessionC *colly.Collector
	loginC   *colly.Collector
	csrfC    *colly.Collector
	searchC  *colly.Collector
	logoutC  *colly.Collector

	csrfToken   *string
	loginState  *loginSharedState
	searchState *searchSharedState
}

func NewDasi(baseC *colly.Collector) parsers.Parser {
	baseC.AllowURLRevisit = true
	baseC.UserAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/137.0.0.0 Safari/537.36"

	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.TLSHandshakeTimeout = 30 * time.Second
	baseC.WithTransport(transport)

	baseC.SetRequestTimeout(60 * time.Second)

	d := &Dasi{
		sessionC:    baseC,
		loginC:      baseC.Clone(),
		csrfC:       baseC.Clone(),
		searchC:     baseC.Clone(),
		logoutC:     baseC.Clone(),
		csrfToken:   &poolCSRFToken,
		loginState:  &loginSharedState{},
		searchState: &searchSharedState{},
	}

	d.configureLogin()
	d.configureSearch()

	return d
}
