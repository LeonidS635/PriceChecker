package dasi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/internal/dto"
	"github.com/LeonidS635/PriceChecker/backend/internal/dto/conditions"
	"github.com/gocolly/colly/v2"
)

var invalidFilterChars = regexp.MustCompile(`[^a-zA-Z0-9 ]+`)

type searchParams struct {
	Filters                 []string `json:"filters"`
	PageSize                int      `json:"pageSize"`
	LastInvID               string   `json:"lastInvId"`
	LastSecInvID            string   `json:"lastSecInvId"`
	ConditionCodes          []string `json:"conditionCodes"`
	Locations               []string `json:"locations"`
	TraceTypes              []string `json:"traceTypes"`
	Tags                    []string `json:"tags"`
	LeadTime                any      `json:"leadTime"`
	InventoryFilter         string   `json:"inventoryFilter"`
	TypeOfSearch            string   `json:"typeOfSearch"`
	Exact                   string   `json:"exact"`
	IsMobile                bool     `json:"isMobile"`
	ContinuesSearchRecordID *string  `json:"continuesSearchRecordId"`
	TypedQuery              string   `json:"typedQuery"`
}

type searchResponse struct {
	Body struct {
		Products []struct {
			Name        string `json:"productName"`
			Description string `json:"productDescription"`
			Details     []struct {
				Price     float32 `json:"price"`
				Condition string  `json:"conditionCodeName"`
				QTY       int     `json:"quantityAv"`
				LeadTime  float32 `json:"leadTime"`
				Warehouse string  `json:"location"`
				TraceName string  `json:"traceName"`
				TraceTag  string  `json:"traceTag"`
			} `json:"productDetails"`
		} `json:"results"`
	} `json:"returnValue"`
}

func (d Dasi) configureSearch() {
	d.searchC.OnResponse(func(r *colly.Response) {
		var resp searchResponse
		if err := json.Unmarshal(r.Body, &resp); err != nil {
			d.searchState.err = fmt.Errorf("decode DASI search response: %w", err)
			return
		}

		for _, product := range resp.Body.Products {
			if !strings.EqualFold(product.Name, d.searchState.requestedPN) {
				continue
			}

			for _, details := range product.Details {
				d.searchState.offers = append(d.searchState.offers, dto.Offer{
					PartNumber:       product.Name,
					Description:      product.Description,
					Condition:        conditions.GetID(details.Condition),
					Price:            details.Price,
					QTY:              details.QTY,
					LeadTime:         fmt.Sprintf("%d days", int(details.LeadTime)),
					Warehouse:        details.Warehouse,
					OtherInformation: fmt.Sprintf("Trace: %s | %s", details.TraceName, details.TraceTag),
				})
			}
		}
	})
}

func (d Dasi) Search(ctx context.Context, partNumber string) ([]dto.Offer, error) {
	defer d.searchState.reset()
	d.searchState.requestedPN = partNumber

	req := apexRequest[searchParams]{
		Classname: "@udd/01pao00000Jqxvc",
		Method:    "searchPartsAndRecord",
		Params: searchParams{
			Filters:         []string{invalidFilterChars.ReplaceAllString(partNumber, "")},
			PageSize:        100,
			ConditionCodes:  []string{},
			Locations:       []string{},
			TraceTypes:      []string{},
			Tags:            []string{},
			InventoryFilter: "all",
			TypeOfSearch:    "simple",
			Exact:           "false",
			TypedQuery:      partNumber,
		},
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("encode DASI search request: %w", err)
	}

	headers := http.Header{}
	headers.Set("Content-Type", "application/json; charset=utf-8")
	headers.Set("CSRF-Token", *d.csrfToken)
	headers.Set("X-SFDC-Request-Id", fmt.Sprintf("%d%05x", time.Now().UnixMilli(), rand.Uint32N(1<<20)))

	if err := d.searchC.Request(http.MethodPost, searchURL, bytes.NewReader(body), nil, headers); err != nil {
		return nil, err
	}

	return d.searchState.offers, d.searchState.err
}
