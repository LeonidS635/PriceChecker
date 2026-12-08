//go:build e2e

package e2e_test

import (
	"testing"

	"github.com/google/uuid"

	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/searchqueue"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func TestDuplicateResults(t *testing.T) {
	var (
		f       = newFixture(t)
		userID  = uuid.NewString()
		parts   = []string{"PN-1", "PN-2"}
		siteIDs = []uint32{uint32(sites.Aerobay)}
	)

	search := f.createSearch(t, userID, parts, siteIDs)
	tasks := f.readTasks(t, userID, search)

	f.publishResult(t, tasks[0], []searchqueue.OfferMessage{
		{
			PartNumber:  tasks[0].PartNumber,
			Description: new("first result"),
		},
	}, nil)

	f.publishResult(t, tasks[0], nil, &searchqueue.ResultErrorMsg{
		Code:    "duplicate_error",
		Message: "This duplicate must not replace the first result",
	})

	stream := f.watch(t, f.ctx, userID, search.SearchId, nil)
	first := receiveResult(t, stream)

	assertResult(t, &pb.Result{
		TaskId: tasks[0].TaskID.String(),
		Offers: []*pb.Offer{
			{
				PartNumber:  tasks[0].PartNumber,
				Description: new("first result"),
			},
		},
	}, first)

	f.publishResult(t, tasks[1], nil, nil)
	second := receiveResult(t, stream)

	assertResult(t, &pb.Result{TaskId: tasks[1].TaskID.String()}, second)
	assertEOF(t, stream)
}
