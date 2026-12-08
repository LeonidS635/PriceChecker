package storage_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

const (
	searchID         = "20000000-0000-0000-0000-000000000001"
	userID           = "10000000-0000-0000-0000-000000000001"
	taskID           = "30000000-0000-0000-0000-000000000001"
	operationTimeout = time.Minute
	tasksJSON        = `[{"task_id":"30000000-0000-0000-0000-000000000001","part_number":"PN-1","site_id":1},{"task_id":"30000000-0000-0000-0000-000000000002","part_number":"PN-2","site_id":11}]`
)

type requestIDKey struct{}

func newTestSearch() domain.Search {
	return domain.Search{
		ID:       uuid.MustParse(searchID),
		UserID:   uuid.MustParse(userID),
		Deadline: time.UnixMilli(1800000000123),
		Tasks: []domain.Task{
			{
				ID:         uuid.MustParse(taskID),
				PartNumber: "PN-1",
				SiteID:     sites.Aerobay,
			},
			{
				ID:         uuid.MustParse("30000000-0000-0000-0000-000000000002"),
				PartNumber: "PN-2",
				SiteID:     sites.SatAir,
			},
		},
	}
}

func searchFields() map[string]string {
	return map[string]string{
		"user_id":  userID,
		"deadline": "1800000000123",
		"tasks":    tasksJSON,
	}
}

func assertOperationContext(t *testing.T, ctx, parent context.Context, before, after time.Time) {
	t.Helper()

	require.NotNil(t, ctx)
	deadline, ok := ctx.Deadline()
	require.True(t, ok)

	assert.WithinRange(t, deadline, before.Add(operationTimeout), after.Add(operationTimeout))
	assert.Equal(t, parent.Value(requestIDKey{}), ctx.Value(requestIDKey{}))
	assert.ErrorIs(t, ctx.Err(), context.Canceled)
	assert.NoError(t, parent.Err())
}

func ptr[T any](value T) *T {
	return &value
}

func fullOffer() domain.Offer {
	return domain.Offer{
		PartNumber:       "PN-1",
		Description:      ptr("Seal"),
		Price:            &domain.Price{Dollars: 125, Cents: 50},
		QTY:              ptr(int32(0)),
		ConditionCode:    ptr(int32(2)),
		Warehouse:        ptr("AMS"),
		LeadTime:         ptr("3 days"),
		Interchangeable:  []string{"PN-2"},
		OtherInformation: []string{"Certified"},
	}
}

const offersJSON = `[
	{
		"part_number": "PN-1",
		"description": "Seal",
		"price": {"dollars": 125, "cents": 50},
		"qty": 0,
		"condition_code": 2,
		"warehouse": "AMS",
		"lead_time": "3 days",
		"interchangeable": ["PN-2"],
		"other_information": ["Certified"]
	},
	{"part_number": "PN-2"},
	{"part_number": "PN-3", "price": {"dollars": 0, "cents": 0}}
]`
