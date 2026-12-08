package nats_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/publisher/nats"
	jetstreammocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/jetstream"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

type requestIDKey struct{}

func TestPublisher_Publish(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name        string
		siteID      sites.ID
		wantSubject string
		publishErr  error
	}{
		{
			name:        "routes_aerobay_to_configured_subject",
			siteID:      sites.Aerobay,
			wantSubject: "custom.tasks.aerobay",
		},
		{
			name:        "routes_satair_to_configured_subject",
			siteID:      sites.SatAir,
			wantSubject: "custom.tasks.satair",
		},
		{
			name:        "propagates_publication_error",
			siteID:      sites.Aerobay,
			wantSubject: "custom.tasks.aerobay",
			publishErr:  errors.New("publication failed"),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				ctx = context.WithValue(t.Context(), requestIDKey{}, "publish-request")
				js  = jetstreammocks.NewJetStream(t)
				cfg = nats.Config{
					Subjects: map[sites.ID]string{
						sites.Aerobay: "custom.tasks.aerobay",
						sites.SatAir:  "custom.tasks.satair",
					},
					PublishTimeout: 13 * time.Second,
				}
				publisher        = nats.NewPublisher(js, cfg)
				payload          = []byte("task payload")
				deduplicationKey = "task-123"
				publishCtx       context.Context
			)
			js.EXPECT().Publish(mock.Anything, tc.wantSubject, payload,
				mock.FunctionalOptions(jetstream.WithMsgID(deduplicationKey))).
				Run(func(ctx context.Context, _ string, _ []byte, _ ...jetstream.PublishOpt) {
					assert.NoError(t, ctx.Err())
					publishCtx = ctx
				}).Return(nil, tc.publishErr).Once()

			before := time.Now()
			err := publisher.Publish(ctx, tc.siteID, deduplicationKey, payload)
			after := time.Now()

			if tc.publishErr != nil {
				assert.ErrorIs(t, err, tc.publishErr)
			} else {
				assert.NoError(t, err)
			}
			require.NotNil(t, publishCtx)
			deadline, ok := publishCtx.Deadline()
			require.True(t, ok)

			assert.WithinRange(t, deadline, before.Add(cfg.PublishTimeout), after.Add(cfg.PublishTimeout))
			assert.Equal(t, "publish-request", publishCtx.Value(requestIDKey{}))
			assert.ErrorIs(t, publishCtx.Err(), context.Canceled)
			assert.NoError(t, ctx.Err())
		})
	}
}
