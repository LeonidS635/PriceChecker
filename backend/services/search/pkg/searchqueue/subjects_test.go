package searchqueue_test

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/searchqueue"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func TestTaskSubject(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name   string
		siteID sites.ID
		want   string
	}{
		{
			name:   "routes_aerobay_tasks",
			siteID: sites.Aerobay,
			want:   "search.tasks.1",
		},
		{
			name:   "routes_satair_tasks",
			siteID: sites.SatAir,
			want:   "search.tasks.11",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := searchqueue.TaskSubject(tc.siteID)

			assert.Equal(t, tc.want, got)
		})
	}
}
