package fieldparse

import (
	"strconv"
	"strings"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/collyx"
)

func Uint32(x *collyx.Extractor) (uint32, error) {
	n, err := strconv.ParseUint(strings.ReplaceAll(x.Text(""), " ", ""), 10, 32)
	return uint32(n), err
}

func Int32(x *collyx.Extractor) (int32, error) {
	n, err := strconv.ParseInt(strings.ReplaceAll(x.Text(""), " ", ""), 10, 32)
	return int32(n), err
}
