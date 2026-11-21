package fieldparse

import (
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/collyx"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
)

// ConditionCode parses the extractor node's text as models.ConditionCode.
func ConditionCode(x *collyx.Extractor) (models.ConditionCode, error) {
	return models.ParseConditionCode(x.Text(""))
}
