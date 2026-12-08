//go:build e2e

package e2e_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func TestSearchExpiration(t *testing.T) {
	var (
		f       = newFixture(t)
		userID  = uuid.NewString()
		parts   = []string{"PN-1", "PN-2"}
		siteIDs = []uint32{uint32(sites.Aerobay)}
	)

	search := f.createSearch(t, userID, parts, siteIDs)
	tasks := f.readTasks(t, userID, search)

	stream := f.watch(t, f.ctx, userID, search.SearchId, nil)
	f.publishResult(t, tasks[0], nil, nil)
	first := receiveResult(t, stream)

	assertResult(t, &pb.Result{TaskId: tasks[0].TaskID.String()}, first)

	_, err := stream.Recv()

	require.Equal(t, codes.DeadlineExceeded, status.Code(err))
	require.NoError(t, f.ctx.Err(), "the search deadline must expire before the client deadline")

	ctx, cancel := context.WithTimeout(f.ctx, operationTimeout)
	defer cancel()

	require.EventuallyWithT(t, func(collect *assert.CollectT) {
		_, err := f.client.GetSearch(userContext(ctx, userID), &pb.GetSearchRequest{
			SearchId: search.SearchId,
		})

		assert.Equal(collect, codes.NotFound, status.Code(err))
	}, operationTimeout, 20*time.Millisecond)

	f.publishResult(t, tasks[1], nil, nil)

	_, err = f.client.GetSearch(userContext(f.ctx, userID), &pb.GetSearchRequest{
		SearchId: search.SearchId,
	})

	assert.Equal(t, codes.NotFound, status.Code(err))

	lateWatch := f.watch(t, f.ctx, userID, search.SearchId, nil)
	_, err = lateWatch.Recv()

	assert.Equal(t, codes.NotFound, status.Code(err))
}
