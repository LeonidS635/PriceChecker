package parser

import (
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/collyx"
	"github.com/LeonidS635/PriceChecker/backend/services/search/searcher/internal/domain/models"
)

// Condition parses the extractor node's text as models.Condition.
func Condition(x *collyx.Extractor) (models.Condition, error) {
	return models.ParseCondition(x.Text(""))
}
