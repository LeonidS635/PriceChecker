//go:build e2e

package e2e_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/protobuf/proto"

	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/searchqueue"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func TestSearchLifecycle(t *testing.T) {
	var (
		f       = newFixture(t)
		userID  = uuid.NewString()
		parts   = []string{"PN-1", "PN-2"}
		siteIDs = []uint32{
			uint32(sites.Aerobay),
			uint32(sites.SatAir),
		}
	)

	search := f.createSearch(t, userID, parts, siteIDs)
	tasks := f.readTasks(t, userID, search)

	pairs := make(map[string][]uint32)
	for _, task := range tasks {
		pairs[task.PartNumber] = append(pairs[task.PartNumber], task.SiteID)
	}

	assert.Len(t, pairs, 2)
	assert.ElementsMatch(t, []uint32{uint32(sites.Aerobay), uint32(sites.SatAir)}, pairs["PN-1"])
	assert.ElementsMatch(t, []uint32{uint32(sites.Aerobay), uint32(sites.SatAir)}, pairs["PN-2"])

	loaded, err := f.client.GetSearch(userContext(f.ctx, userID), &pb.GetSearchRequest{
		SearchId: search.SearchId,
	})
	require.NoError(t, err)

	assert.True(t, proto.Equal(search, loaded.Search), "GetSearch must return the created search")

	stream := f.watch(t, f.ctx, userID, search.SearchId, nil)

	steps := []struct {
		name      string
		task      searchqueue.TaskMessage
		offers    []searchqueue.OfferMessage
		resultErr *searchqueue.ResultErrorMsg
		want      *pb.Result
	}{
		{
			name: "preserves_offer_fields",
			task: tasks[0],
			offers: []searchqueue.OfferMessage{
				{
					PartNumber:  tasks[0].PartNumber,
					Description: new("Bearing"),
					Price: &searchqueue.PriceMessage{
						Dollars: 12,
						Cents:   50,
					},
					QTY:              new(int32(0)),
					ConditionCode:    new(int32(2)),
					Warehouse:        new("Paris"),
					LeadTime:         new("2 days"),
					Interchangeable:  []string{"PN-ALT"},
					OtherInformation: []string{"Certificate included"},
				},
			},
			want: &pb.Result{
				TaskId: tasks[0].TaskID.String(),
				Offers: []*pb.Offer{
					{
						PartNumber:  tasks[0].PartNumber,
						Description: new("Bearing"),
						Price: &pb.Price{
							Dollars: 12,
							Cents:   50,
						},
						Qty:              new(int32(0)),
						ConditionCode:    new(int32(2)),
						Warehouse:        new("Paris"),
						LeadTime:         new("2 days"),
						Interchangeable:  []string{"PN-ALT"},
						OtherInformation: []string{"Certificate included"},
					},
				},
			},
		},
		{
			name: "returns_empty_result",
			task: tasks[1],
			want: &pb.Result{
				TaskId: tasks[1].TaskID.String(),
			},
		},
		{
			name: "returns_task_error_without_failing_stream",
			task: tasks[2],
			resultErr: &searchqueue.ResultErrorMsg{
				Code:    "site_unavailable",
				Message: "Supplier is unavailable",
			},
			want: &pb.Result{
				TaskId: tasks[2].TaskID.String(),
				Error: &pb.ResultError{
					Code:    "site_unavailable",
					Message: "Supplier is unavailable",
				},
			},
		},
		{
			name: "continues_after_task_error",
			task: tasks[3],
			want: &pb.Result{
				TaskId: tasks[3].TaskID.String(),
			},
		},
	}

	for _, step := range steps {
		t.Logf("step: %s", step.name)
		f.publishResult(t, step.task, step.offers, step.resultErr)

		got := receiveResult(t, stream)

		assertResult(t, step.want, got)
	}

	assertEOF(t, stream)
}
