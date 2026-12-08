package searchqueue

import (
	"strconv"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

// ResultSubject is the shared subject for search results.
const ResultSubject = "search.results"

// TaskSubject returns the task subject for a site.
func TaskSubject(siteID sites.ID) string {
	return "search.tasks." + strconv.FormatUint(uint64(siteID), 10)
}
