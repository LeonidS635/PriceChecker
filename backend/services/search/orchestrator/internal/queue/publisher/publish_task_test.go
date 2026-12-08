package publisher_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/domain"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/publisher"
	publishermocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/queue/publisher"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func TestPublisher_PublishTask(t *testing.T) {
	t.Parallel()

	t.Run("publication", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name       string
			publishErr error
		}{
			{
				name: "encodes_task_and_passes_routing_and_deduplication_key",
			},
			{
				name:       "propagates_publication_error",
				publishErr: errors.New("publication failed"),
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx       = t.Context()
					transport = publishermocks.NewMessagePublisher(t)
					p         = publisher.New(transport)
					searchID  = uuid.MustParse("20000000-0000-0000-0000-000000000001")
					userID    = uuid.MustParse("10000000-0000-0000-0000-000000000001")
					task      = domain.Task{
						ID:         uuid.MustParse("30000000-0000-0000-0000-000000000001"),
						PartNumber: "PN-1",
						SiteID:     sites.SatAir,
					}
					payload []byte
				)
				transport.EXPECT().
					Publish(ctx, task.SiteID, task.ID.String(), mock.MatchedBy(json.Valid)).
					Run(func(_ context.Context, _ sites.ID, _ string, data []byte) {
						payload = data
					}).
					Return(tc.publishErr).
					Once()

				err := p.PublishTask(ctx, searchID, userID, task)

				if tc.publishErr != nil {
					assert.ErrorIs(t, err, tc.publishErr)
				} else {
					require.NoError(t, err)
				}

				assert.JSONEq(t, `{
					"task_id":"30000000-0000-0000-0000-000000000001",
					"search_id":"20000000-0000-0000-0000-000000000001",
					"user_id":"10000000-0000-0000-0000-000000000001",
					"site_id":11,
					"part_number":"PN-1"
				}`, string(payload))
			})
		}
	})

	t.Run("does_not_publish_when_encoding_fails", func(t *testing.T) {
		t.Parallel()

		transport := publishermocks.NewMessagePublisher(t)
		p := publisher.New(transport)

		err := p.PublishTask(t.Context(), uuid.Nil, uuid.Nil, domain.Task{})

		assert.Error(t, err)
	})
}
