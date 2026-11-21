package aerobay

import (
	"context"
	"net/http"
	"strings"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/collyx"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/apperror"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/parsers-registry/parsers/common/fieldparse"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/parsers-registry/parsers/common/pagination"
)

const (
	exactResultsSelector   = "#resultLists"
	containResultsSelector = "#resultLists2"
	productCardSelector    = "div.parent_product_box_list"
	partNumberSelector     = "div.div_first_box h5"
	descriptionSelector    = "div.div_first_box p[title]"
	conditionSelector      = "div.div_cc div.product_infos_inside_product_box_list"
	qtySelector            = "div.div_qty div.product_infos_inside_product_box_list"
	warehouseSelector      = "div.div_location span[title]"
	leadTimeSelector       = "div.div_lead_time div.product_infos_inside_product_box_list"
	paginationSelector     = "ul.pagination a"

	priceCellSelector   = "div.div_log_in div.product_infos_inside_product_box_list"
	priceWidgetSelector = "span.price_product_list_result"
	priceAskSelector    = priceWidgetSelector + " > span.red-text"
	priceValueSelector  = priceWidgetSelector + " > span.blue-text"
	priceMajorSelector  = priceValueSelector + " > span:nth-child(2)"
	priceMinorSelector  = priceValueSelector + " > sup"
)

func (a AeroBay) Search(ctx context.Context, cookies []*http.Cookie, partNumber string) ([]models.Offer, error) {
	c := collyx.NewCollector(append(a.collectorOpts, collyx.WithContext(ctx))...)
	c.SetCookies(searchURL, cookies)

	pager := pagination.New(buildPartSearchURL(partNumber), pagination.WithLimit(20))

	var offers []models.Offer
	c.OnHTMLRequired("body", func(body *collyx.Extractor) error {
		if priceText := body.OptText(priceCellSelector); priceText != nil && strings.EqualFold(*priceText, "Log in") {
			return &apperror.Error{Kind: apperror.ErrUnauthorized}
		}

		exact := body.OptSub(exactResultsSelector)
		if exact.Empty() {
			// No exact block: contain list proves we are still on a search page.
			body.Check(!body.OptSub(containResultsSelector).Empty(), "search result lists missing")
			return nil
		}

		exact.Each(productCardSelector, func(_ int, card *collyx.Extractor) {
			offers = append(offers, parseOffer(card))
		})

		body.Each(paginationSelector, func(_ int, link *collyx.Extractor) {
			if label := link.OptText(""); label == nil || !strings.EqualFold(*label, "Next") {
				return
			}

			if class := link.OptAttr("", "class"); class != nil && *class == "disabled" {
				return
			}
			err := pager.SetNext(link.Attr("", "href"))

			body.Check(err == nil, "invalid next page href")
		})

		return nil
	})

	if err := pager.Follow(c); err != nil {
		return nil, err
	}

	return offers, nil
}

func parseOffer(x *collyx.Extractor) models.Offer {
	offer := models.Offer{
		PartNumber:    x.Text(partNumberSelector),
		Description:   x.OptAttr(descriptionSelector, "title"),
		ConditionCode: new(x.Parse(conditionSelector, fieldparse.ConditionCode)),
		QTY:           new(x.Parse(qtySelector, fieldparse.Int32)),
		Price:         x.Parse(priceCellSelector, parsePrice),
		Warehouse:     x.OptAttr(warehouseSelector, "title"),
		LeadTime:      x.OptText(leadTimeSelector),
	}
	if offer.LeadTime != nil && strings.EqualFold(*offer.LeadTime, "N/A") {
		offer.LeadTime = nil
	}

	return offer
}

func parsePrice(x *collyx.Extractor) (*models.Price, error) {
	if x.OptSelection(priceAskSelector).Length() > 0 {
		return nil, nil
	}

	price := models.Price{
		Dollars: x.Parse(priceMajorSelector, fieldparse.Uint32),
		Cents:   x.Parse(priceMinorSelector, fieldparse.Uint32),
	}

	return &price, nil
}
