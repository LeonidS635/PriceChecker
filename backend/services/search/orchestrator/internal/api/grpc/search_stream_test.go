package grpc

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	grpcmocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/grpc"
	pb "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/pkg/pb/orchestrator"
)

func TestHandler_ResultToProto(t *testing.T) {
	t.Parallel()

	var (
		description = "Seal"
		qty         = int32(0)
		condition   = int32(2)
		warehouse   = "AMS"
		leadTime    = "3 days"
	)
	testCases := []struct {
		name       string
		offers     []domain.Offer
		resultErr  *domain.ResultError
		wantOffers []*pb.Offer
		wantError  *pb.ResultError
	}{
		{
			name: "maps_offers_and_preserves_optional_fields",
			offers: []domain.Offer{
				{
					PartNumber:       "PN-1",
					Description:      &description,
					Price:            &domain.Price{Dollars: 125, Cents: 50},
					QTY:              &qty,
					ConditionCode:    &condition,
					Warehouse:        &warehouse,
					LeadTime:         &leadTime,
					Interchangeable:  []string{"PN-2"},
					OtherInformation: []string{"Certified"},
				},
				{
					PartNumber: "PN-2",
				},
			},
			wantOffers: []*pb.Offer{
				{
					PartNumber:       "PN-1",
					Description:      &description,
					Price:            &pb.Price{Dollars: 125, Cents: 50},
					Qty:              &qty,
					ConditionCode:    &condition,
					Warehouse:        &warehouse,
					LeadTime:         &leadTime,
					Interchangeable:  []string{"PN-2"},
					OtherInformation: []string{"Certified"},
				},
				{
					PartNumber: "PN-2",
				},
			},
		},
		{
			name:       "returns_empty_offers_for_success_without_matches",
			wantOffers: []*pb.Offer{},
		},
		{
			name:      "prefers_task_error_over_offers",
			offers:    []domain.Offer{{PartNumber: "PN-1"}},
			resultErr: &domain.ResultError{Code: "unavailable", Message: "Site unavailable"},
			wantError: &pb.ResultError{Code: "unavailable", Message: "Site unavailable"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				h      = newTestHandler(t, nil, nil, nil)
				record = domain.ResultRecord{
					Position: domain.ResultPosition{Cursor: "1700000000000-1", Offset: 2},
					Result: domain.Result{
						SearchID: uuid.MustParse(testSearchID),
						TaskID:   uuid.MustParse(testTaskID),
						Offers:   tc.offers,
						Error:    tc.resultErr,
					},
				}
			)

			got, err := h.resultToProto(record)

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, testTaskID, got.TaskId)
			assert.Equal(t, tc.wantOffers, got.Offers)
			assert.Equal(t, tc.wantError, got.Error)

			position, err := h.decodeCursor(record.Result.SearchID, got.Cursor)

			require.NoError(t, err)
			assert.Equal(t, record.Position, position)
		})
	}
}

func TestSearchStream_SendResult(t *testing.T) {
	t.Parallel()

	t.Run("sends_response", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name    string
			sendErr error
		}{
			{
				name: "sends_converted_result",
			},
			{
				name:    "propagates_send_error",
				sendErr: errors.New("send failed"),
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					h      = newTestHandler(t, nil, nil, nil)
					stream = grpcmocks.NewServerStreamingServer[pb.WatchSearchResponse](t)
					s      = &searchStream{stream: stream, handler: h}
					record = domain.ResultRecord{
						Position: domain.ResultPosition{Cursor: "1700000000000-1", Offset: 2},
						Result:   domain.Result{SearchID: uuid.MustParse(testSearchID), TaskID: uuid.MustParse(testTaskID)},
					}
				)
				cursor, err := h.encodeCursor(record.Result.SearchID, record.Position)
				require.NoError(t, err)
				stream.EXPECT().Send(&pb.WatchSearchResponse{Result: &pb.Result{
					TaskId: testTaskID,
					Cursor: cursor,
					Offers: []*pb.Offer{},
				}}).Return(tc.sendErr).Once()

				err = s.SendResult(t.Context(), record)

				if tc.sendErr != nil {
					assert.ErrorIs(t, err, tc.sendErr)

					return
				}

				assert.NoError(t, err)
			})
		}
	})

	t.Run("does_not_send_when_cursor_encoding_fails", func(t *testing.T) {
		t.Parallel()

		var (
			h      = newTestHandler(t, nil, nil, nil)
			stream = grpcmocks.NewServerStreamingServer[pb.WatchSearchResponse](t)
			s      = &searchStream{stream: stream, handler: h}
		)
		h.cfg.CursorSigningKey = nil

		err := s.SendResult(t.Context(), domain.ResultRecord{})

		require.Error(t, err)
		assert.ErrorContains(t, err, "send result: encode cursor:")
	})

	t.Run("returns_on_cancellation_while_send_is_blocked", func(t *testing.T) {
		t.Parallel()

		var (
			stream   = grpcmocks.NewServerStreamingServer[pb.WatchSearchResponse](t)
			s        = &searchStream{stream: stream, handler: newTestHandler(t, nil, nil, nil)}
			started  = make(chan struct{})
			release  = make(chan struct{})
			sent     = make(chan struct{})
			returned = make(chan error, 1)
			record   = domain.ResultRecord{
				Position: domain.ResultPosition{Cursor: "1700000000000-1", Offset: 2},
				Result:   domain.Result{SearchID: uuid.MustParse(testSearchID), TaskID: uuid.MustParse(testTaskID)},
			}
		)
		ctx, cancel := context.WithCancel(t.Context())
		t.Cleanup(cancel)
		cursor, err := s.handler.encodeCursor(record.Result.SearchID, record.Position)
		require.NoError(t, err)
		stream.EXPECT().Send(&pb.WatchSearchResponse{Result: &pb.Result{
			TaskId: testTaskID,
			Cursor: cursor,
			Offers: []*pb.Offer{},
		}}).RunAndReturn(func(*pb.WatchSearchResponse) error {
			close(started)
			<-release
			close(sent)
			return nil
		}).Once()
		t.Cleanup(func() {
			close(release)
			select {
			case <-sent:
			case <-time.After(5 * time.Second):
				t.Error("Send did not finish after release")
			}
		})

		go func() { returned <- s.SendResult(ctx, record) }()
		select {
		case <-started:
		case <-time.After(5 * time.Second):
			t.Fatal("Send was not called")
		}
		cancel()

		select {
		case err := <-returned:
			assert.ErrorIs(t, err, context.Canceled)
		case <-time.After(5 * time.Second):
			t.Fatal("SendResult did not return on cancellation")
		}
	})
}
