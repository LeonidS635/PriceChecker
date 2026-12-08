//go:build e2e

package e2e_test

import (
	"context"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func TestResumeSearch(t *testing.T) {
	var (
		f       = newFixture(t)
		userID  = uuid.NewString()
		parts   = []string{"PN-1", "PN-2", "PN-3"}
		siteIDs = []uint32{uint32(sites.Aerobay)}
	)

	search := f.createSearch(t, userID, parts, siteIDs)
	tasks := f.readTasks(t, userID, search)

	ctx, cancel := context.WithCancel(f.ctx)
	t.Cleanup(cancel)

	firstStream := f.watch(t, ctx, userID, search.SearchId, nil)
	f.publishResult(t, tasks[0], nil, nil)

	first := receiveResult(t, firstStream)

	assertResult(t, &pb.Result{TaskId: tasks[0].TaskID.String()}, first)

	cancel()
	_, err := firstStream.Recv()
	require.Equal(t, codes.Canceled, status.Code(err))

	// This result arrives while the client is disconnected.
	f.publishResult(t, tasks[1], nil, nil)

	resumed := f.watch(t, f.ctx, userID, search.SearchId, &first.Cursor)
	second := receiveResult(t, resumed)

	assertResult(t, &pb.Result{TaskId: tasks[1].TaskID.String()}, second)
	assert.NotEqual(t, first.Cursor, second.Cursor)

	f.publishResult(t, tasks[2], nil, nil)
	third := receiveResult(t, resumed)

	assertResult(t, &pb.Result{TaskId: tasks[2].TaskID.String()}, third)
	assert.NotEqual(t, second.Cursor, third.Cursor)
	assertEOF(t, resumed)

	completed := f.watch(t, f.ctx, userID, search.SearchId, &third.Cursor)

	assertEOF(t, completed)
}
