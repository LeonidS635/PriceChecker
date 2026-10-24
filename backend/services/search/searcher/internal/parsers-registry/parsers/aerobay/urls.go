package aerobay

import (
	"net/url"
	"strings"
)

const (
	domain    = "www.aero-bay.com"
	searchURL = "https://www.aero-bay.com/q"
)

func buildPartSearchURL(partNumber string) string {
	u, _ := url.Parse(searchURL)
	q := u.Query()
	q.Set("searchType", "PART_NUMBER")
	q.Set("item", strings.ToUpper(partNumber))
	u.RawQuery = q.Encode()

	return u.String()
}
