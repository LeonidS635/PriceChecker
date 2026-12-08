package workflow_test

import (
	"time"

	"github.com/google/uuid"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

type requestIDKey struct{}

func newTestSearch() domain.Search {
	return domain.Search{
		ID:       uuid.MustParse("20000000-0000-0000-0000-000000000001"),
		UserID:   uuid.MustParse("10000000-0000-0000-0000-000000000001"),
		Deadline: time.Now().Add(time.Hour),
		Tasks: []domain.Task{
			{
				ID:         uuid.MustParse("30000000-0000-0000-0000-000000000001"),
				PartNumber: "PN-1",
				SiteID:     sites.Aerobay,
			},
			{
				ID:         uuid.MustParse("30000000-0000-0000-0000-000000000002"),
				PartNumber: "PN-1",
				SiteID:     sites.SatAir,
			},
		},
	}
}
