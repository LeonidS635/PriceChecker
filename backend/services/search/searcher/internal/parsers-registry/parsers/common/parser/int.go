package parser

import (
	"strconv"
	"strings"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/collyx"
)

// Int parses the extractor node's text as int.
func Int(x *collyx.Extractor) (int, error) {
	return strconv.Atoi(strings.ReplaceAll(x.Text(""), " ", ""))
}
