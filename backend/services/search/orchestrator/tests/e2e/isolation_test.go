//go:build e2e

package e2e_test

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func TestSearchIsolation(t *testing.T) {
	var (
		f           = newFixture(t)
		firstOwner  = uuid.NewString()
		secondOwner = uuid.NewString()
		siteIDs     = []uint32{uint32(sites.Aerobay)}
	)

	firstSearch := f.createSearch(t, firstOwner, []string{"PN-1"}, siteIDs)
	firstTasks := f.readTasks(t, firstOwner, firstSearch)

	secondSearch := f.createSearch(t, secondOwner, []string{"PN-2"}, siteIDs)
	secondTasks := f.readTasks(t, secondOwner, secondSearch)

	f.publishResult(t, secondTasks[0], nil, nil)
	f.publishResult(t, firstTasks[0], nil, nil)

	_, err := f.client.GetSearch(userContext(f.ctx, secondOwner), &pb.GetSearchRequest{
		SearchId: firstSearch.SearchId,
	})

	assert.Equal(t, codes.PermissionDenied, status.Code(err))

	forbidden := f.watch(t, f.ctx, secondOwner, firstSearch.SearchId, nil)
	_, err = forbidden.Recv()

	assert.Equal(t, codes.PermissionDenied, status.Code(err))

	firstStream := f.watch(t, f.ctx, firstOwner, firstSearch.SearchId, nil)
	first := receiveResult(t, firstStream)

	assertResult(t, &pb.Result{TaskId: firstTasks[0].TaskID.String()}, first)
	assertEOF(t, firstStream)

	wrongCursor := f.watch(t, f.ctx, secondOwner, secondSearch.SearchId, &first.Cursor)
	_, err = wrongCursor.Recv()

	assert.Equal(t, codes.InvalidArgument, status.Code(err))

	secondStream := f.watch(t, f.ctx, secondOwner, secondSearch.SearchId, nil)
	second := receiveResult(t, secondStream)

	assertResult(t, &pb.Result{TaskId: secondTasks[0].TaskID.String()}, second)
	assertEOF(t, secondStream)
}
