//go:build e2e

package e2e_test

import (
	"testing"

	"github.com/google/uuid"

	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func TestInvalidResults(t *testing.T) {
	var (
		f       = newFixture(t)
		userID  = uuid.NewString()
		parts   = []string{"PN-1"}
		siteIDs = []uint32{uint32(sites.Aerobay)}
	)

	search := f.createSearch(t, userID, parts, siteIDs)
	tasks := f.readTasks(t, userID, search)
	stream := f.watch(t, f.ctx, userID, search.SearchId, nil)

	f.publishPayload(t, []byte(`{"task_id":`))

	unrelated := tasks[0]
	unrelated.TaskID = uuid.New()
	f.publishResult(t, unrelated, nil, nil)

	f.publishResult(t, tasks[0], nil, nil)
	result := receiveResult(t, stream)

	assertResult(t, &pb.Result{TaskId: tasks[0].TaskID.String()}, result)
	assertEOF(t, stream)
}
