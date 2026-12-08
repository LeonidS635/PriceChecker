package consumer_test

import (
	"errors"
	"io"
	"log/slog"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/consumer"
	consumermocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/queue/consumer"
)

func TestConsumer_Run(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name      string
		sourceErr error
	}{
		{
			name: "passes_context_and_itself_as_handler",
		},
		{
			name:      "propagates_source_error",
			sourceErr: errors.New("source stopped"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				ctx    = t.Context()
				source = consumermocks.NewResultSource(t)
				saver  = consumermocks.NewResultSaver(t)
				c      = consumer.New(source, saver, slog.New(slog.NewTextHandler(io.Discard, nil)))
			)
			source.EXPECT().Run(ctx, c).Return(tc.sourceErr).Once()

			err := c.Run(ctx)

			if tc.sourceErr != nil {
				assert.ErrorIs(t, err, tc.sourceErr)

				return
			}

			assert.NoError(t, err)
		})
	}
}

func TestConsumer_Handle(t *testing.T) {
	t.Parallel()

	var (
		searchID = uuid.MustParse("20000000-0000-0000-0000-000000000001")
		taskID   = uuid.MustParse("30000000-0000-0000-0000-000000000001")
	)

	t.Run("maps_offers_to_domain", func(t *testing.T) {
		t.Parallel()

		var (
			ctx         = t.Context()
			source      = consumermocks.NewResultSource(t)
			saver       = consumermocks.NewResultSaver(t)
			c           = consumer.New(source, saver, slog.New(slog.NewTextHandler(io.Discard, nil)))
			description = "Seal"
			qty         = int32(0)
			condition   = int32(2)
			warehouse   = "AMS"
			leadTime    = "3 days"
			want        = domain.Result{
				SearchID: searchID,
				TaskID:   taskID,
				Offers: []domain.Offer{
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
			}
			payload = []byte(`{
				"search_id":"20000000-0000-0000-0000-000000000001",
				"task_id":"30000000-0000-0000-0000-000000000001",
				"offers":[
					{
						"part_number":"PN-1","description":"Seal",
						"price":{"dollars":125,"cents":50},"qty":0,"condition_code":2,
						"warehouse":"AMS","lead_time":"3 days",
						"interchangeable":["PN-2"],"other_information":["Certified"]
					},
					{"part_number":"PN-2"}
				]
			}`)
		)
		saver.EXPECT().SaveResult(ctx, want).Return(nil).Once()

		handled, err := c.Handle(ctx, payload)

		require.NoError(t, err)
		assert.True(t, handled)
	})

	t.Run("saves_result", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name      string
			payload   string
			resultErr *domain.ResultError
			saveErr   error
		}{
			{
				name:    "saves_empty_result",
				payload: `{"search_id":"20000000-0000-0000-0000-000000000001","task_id":"30000000-0000-0000-0000-000000000001","offers":[]}`,
			},
			{
				name:      "maps_task_error",
				payload:   `{"search_id":"20000000-0000-0000-0000-000000000001","task_id":"30000000-0000-0000-0000-000000000001","error":{"code":"unavailable","message":"Site unavailable"}}`,
				resultErr: &domain.ResultError{Code: "unavailable", Message: "Site unavailable"},
			},
			{
				name:    "propagates_saver_error_for_retry",
				payload: `{"search_id":"20000000-0000-0000-0000-000000000001","task_id":"30000000-0000-0000-0000-000000000001","offers":[]}`,
				saveErr: errors.New("save failed"),
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx    = t.Context()
					source = consumermocks.NewResultSource(t)
					saver  = consumermocks.NewResultSaver(t)
					c      = consumer.New(source, saver, slog.New(slog.NewTextHandler(io.Discard, nil)))
					want   = domain.Result{SearchID: searchID, TaskID: taskID, Offers: []domain.Offer{}, Error: tc.resultErr}
				)
				saver.EXPECT().SaveResult(ctx, want).Return(tc.saveErr).Once()

				handled, err := c.Handle(ctx, []byte(tc.payload))

				if tc.saveErr != nil {
					assert.ErrorIs(t, err, tc.saveErr)
				} else {
					assert.NoError(t, err)
				}
				assert.True(t, handled)
			})
		}
	})

	t.Run("rejects_undecodable_message_without_saving", func(t *testing.T) {
		t.Parallel()

		var (
			source = consumermocks.NewResultSource(t)
			saver  = consumermocks.NewResultSaver(t)
			c      = consumer.New(source, saver, slog.New(slog.NewTextHandler(io.Discard, nil)))
		)

		handled, err := c.Handle(t.Context(), []byte("{"))

		require.NoError(t, err)
		assert.False(t, handled)
	})
}
