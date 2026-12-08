//go:build e2e

package e2e_test

import (
	"context"
	"io"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/protobuf/proto"

	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/searchqueue"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

// Scenarios run sequentially: they share one application and its durable result consumer.
type fixture struct {
	ctx      context.Context
	client   pb.OrchestratorClient
	js       jetstream.JetStream
	tasks    jetstream.Consumer
	iterator jetstream.MessagesContext
	results  jetstream.Consumer
}

func newFixture(t *testing.T) *fixture {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 45*time.Second)
	t.Cleanup(cancel)

	address := os.Getenv("ORCHESTRATOR_E2E_GRPC_ADDRESS")
	require.NotEmpty(t, address)

	conn, err := grpc.NewClient(address, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { assert.NoError(t, conn.Close()) })

	natsURL := os.Getenv("ORCHESTRATOR_E2E_NATS_URL")
	require.NotEmpty(t, natsURL)

	nc, err := nats.Connect(natsURL, nats.Timeout(operationTimeout))
	require.NoError(t, err)
	t.Cleanup(nc.Close)

	js, err := jetstream.New(nc)
	require.NoError(t, err)

	consumerName := "test-" + uuid.NewString()
	// Keep the consumer until cleanup, even while the scenario is not pulling tasks.
	tasks, err := js.CreateConsumer(ctx, tasksStream, jetstream.ConsumerConfig{
		Name:          consumerName,
		Durable:       consumerName,
		FilterSubject: "search.tasks.*",
		DeliverPolicy: jetstream.DeliverNewPolicy,
		AckPolicy:     jetstream.AckExplicitPolicy,
	})
	require.NoError(t, err)
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), operationTimeout)
		defer cleanupCancel()

		assert.NoError(t, js.DeleteConsumer(cleanupCtx, tasksStream, consumerName))
	})

	iterator, err := tasks.Messages(jetstream.PullMaxMessages(1))
	require.NoError(t, err)
	t.Cleanup(iterator.Stop)

	results, err := js.Consumer(ctx, resultsStream, resultsConsumer)
	require.NoError(t, err)

	return &fixture{
		ctx:      ctx,
		client:   pb.NewOrchestratorClient(conn),
		js:       js,
		tasks:    tasks,
		iterator: iterator,
		results:  results,
	}
}

func userContext(ctx context.Context, userID string) context.Context {
	return metadata.NewOutgoingContext(ctx, metadata.Pairs("user-id", userID))
}

func (f *fixture) createSearch(t *testing.T, userID string, parts []string, siteIDs []uint32) *pb.Search {
	t.Helper()

	response, err := f.client.CreateSearch(userContext(f.ctx, userID), &pb.CreateSearchRequest{
		PartNumbers: parts,
		SiteIds:     siteIDs,
	})
	require.NoError(t, err)

	require.NotNil(t, response.GetSearch())
	require.NotEmpty(t, response.Search.SearchId)
	require.Len(t, response.Search.Tasks, len(parts)*len(siteIDs))

	return response.Search
}

func (f *fixture) readTasks(t *testing.T, userID string, search *pb.Search) []searchqueue.TaskMessage {
	t.Helper()

	wantTasks := make(map[string]*pb.Task, len(search.Tasks))
	for _, task := range search.Tasks {
		require.NotEmpty(t, task.TaskId)
		require.NotContains(t, wantTasks, task.TaskId)

		wantTasks[task.TaskId] = task
	}

	ctx, cancel := context.WithTimeout(f.ctx, operationTimeout)
	defer cancel()

	tasks := make([]searchqueue.TaskMessage, 0, len(search.Tasks))
	for range search.Tasks {
		message, err := f.iterator.Next(jetstream.NextContext(ctx))
		require.NoError(t, err)

		task, err := searchqueue.DecodeTask(message.Data())
		require.NoError(t, err)

		want, ok := wantTasks[task.TaskID.String()]
		require.True(t, ok, "unexpected or repeated task %s", task.TaskID)

		assert.Equal(t, search.SearchId, task.SearchID.String())
		assert.Equal(t, userID, task.UserID.String())
		assert.Equal(t, want.PartNumber, task.PartNumber)
		assert.Equal(t, want.SiteId, task.SiteID)
		assert.Equal(t, searchqueue.TaskSubject(sites.ID(task.SiteID)), message.Subject())
		assert.Equal(t, task.TaskID.String(), message.Headers().Get("Nats-Msg-Id"))

		require.NoError(t, message.DoubleAck(ctx))
		delete(wantTasks, task.TaskID.String())
		tasks = append(tasks, task)
	}

	info, err := f.tasks.Info(ctx)
	require.NoError(t, err)

	assert.Zero(t, info.NumPending, "unexpected extra tasks")
	assert.Zero(t, info.NumAckPending, "unexpected prefetched tasks")

	return tasks
}

func (f *fixture) publishResult(t *testing.T, task searchqueue.TaskMessage, offers []searchqueue.OfferMessage, resultErr *searchqueue.ResultErrorMsg) {
	t.Helper()

	payload, err := searchqueue.EncodeResult(searchqueue.ResultMessage{
		SearchID: task.SearchID,
		TaskID:   task.TaskID,
		Offers:   offers,
		Error:    resultErr,
	})
	require.NoError(t, err)

	f.publishPayload(t, payload)
}

func (f *fixture) publishPayload(t *testing.T, payload []byte) {
	t.Helper()

	ctx, cancel := context.WithTimeout(f.ctx, operationTimeout)
	defer cancel()

	// No MsgID: repeated task results must reach the application, not be deduplicated by NATS.
	ack, err := f.js.Publish(ctx, searchqueue.ResultSubject, payload)
	require.NoError(t, err)
	require.False(t, ack.Duplicate)

	// PubAck only confirms storage in NATS. AckFloor confirms the application handled this message.
	require.EventuallyWithT(t, func(collect *assert.CollectT) {
		info, err := f.results.Info(ctx)
		if assert.NoError(collect, err) {
			assert.GreaterOrEqual(collect, info.AckFloor.Stream, ack.Sequence)
		}
	}, operationTimeout, 20*time.Millisecond)
}

func (f *fixture) watch(t *testing.T, ctx context.Context, userID, searchID string, after *string) pb.Orchestrator_WatchSearchClient {
	t.Helper()

	stream, err := f.client.WatchSearch(userContext(ctx, userID), &pb.WatchSearchRequest{
		SearchId:    searchID,
		AfterCursor: after,
	})
	require.NoError(t, err)

	return stream
}

func receiveResult(t *testing.T, stream pb.Orchestrator_WatchSearchClient) *pb.Result {
	t.Helper()

	response, err := stream.Recv()
	require.NoError(t, err)

	require.NotNil(t, response.GetResult())
	require.NotEmpty(t, response.Result.Cursor)

	return response.Result
}

func assertResult(t *testing.T, want, got *pb.Result) {
	t.Helper()

	withoutCursor := proto.Clone(got).(*pb.Result)
	withoutCursor.Cursor = ""

	assert.True(t, proto.Equal(want, withoutCursor), "want: %s\ngot: %s", want, withoutCursor)
}

func assertEOF(t *testing.T, stream pb.Orchestrator_WatchSearchClient) {
	t.Helper()

	_, err := stream.Recv()
	assert.ErrorIs(t, err, io.EOF)
}
