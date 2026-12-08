package nats

import (
	"errors"
	"io"
	"log/slog"
	"testing"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	jetstreammocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/jetstream"
	consumermocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/queue/consumer"
)

func TestNewConsumer(t *testing.T) {
	t.Parallel()

	wantErr := errors.New("broker failure")
	testCases := []struct {
		name        string
		createErr   error
		messagesErr error
	}{
		{
			name: "configures_consumer_and_message_iterator",
		},
		{
			name:      "propagates_consumer_creation_error",
			createErr: wantErr,
		},
		{
			name:        "propagates_message_iterator_error",
			messagesErr: wantErr,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var (
				ctx            = t.Context()
				js             = jetstreammocks.NewJetStream(t)
				brokerConsumer = jetstreammocks.NewConsumer(t)
				iter           = jetstreammocks.NewMessagesContext(t)
				log            = slog.New(slog.NewTextHandler(io.Discard, nil))
				cfg            = Config{
					Stream:        "custom-results-stream",
					Subject:       "custom.results",
					Durable:       "custom-orchestrator",
					AckWait:       17 * time.Second,
					MaxDeliver:    4,
					MaxAckPending: 9,
				}
			)
			js.EXPECT().CreateOrUpdateConsumer(ctx, cfg.Stream, jetstream.ConsumerConfig{
				Durable:       cfg.Durable,
				FilterSubject: cfg.Subject,
				AckPolicy:     jetstream.AckExplicitPolicy,
				AckWait:       cfg.AckWait,
				MaxDeliver:    cfg.MaxDeliver,
				MaxAckPending: cfg.MaxAckPending,
			}).Return(brokerConsumer, tc.createErr).Once()
			if tc.createErr == nil {
				brokerConsumer.EXPECT().Messages([]jetstream.PullMessagesOpt{jetstream.PullMaxMessages(1)}).
					Return(iter, tc.messagesErr).Once()
			}

			got, err := NewConsumer(ctx, js, cfg, log)

			if tc.createErr != nil || tc.messagesErr != nil {
				assert.ErrorIs(t, err, wantErr)
				assert.Nil(t, got)

				return
			}

			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Same(t, iter, got.iter)
			assert.Same(t, log, got.log)
		})
	}
}

func TestConsumer_Run(t *testing.T) {
	t.Parallel()

	t.Run("processes_message_and_continues_reading", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name         string
			handled      bool
			handleErr    error
			setupMessage func(*jetstreammocks.Msg)
		}{
			{
				name:    "acknowledges_processed_message",
				handled: true,
				setupMessage: func(msg *jetstreammocks.Msg) {
					msg.EXPECT().Ack().Return(nil).Once()
				},
			},
			{
				name: "terminates_rejected_message",
				setupMessage: func(msg *jetstreammocks.Msg) {
					msg.EXPECT().Term().Return(nil).Once()
				},
			},
			{
				name:      "leaves_processing_failure_unacknowledged",
				handled:   true,
				handleErr: errors.New("handler failed"),
			},
			{
				name:    "continues_after_ack_failure",
				handled: true,
				setupMessage: func(msg *jetstreammocks.Msg) {
					msg.EXPECT().Ack().Return(errors.New("ack failed")).Once()
				},
			},
			{
				name: "continues_after_term_failure",
				setupMessage: func(msg *jetstreammocks.Msg) {
					msg.EXPECT().Term().Return(errors.New("term failed")).Once()
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				var (
					ctx     = t.Context()
					iter    = jetstreammocks.NewMessagesContext(t)
					msg     = jetstreammocks.NewMsg(t)
					handler = consumermocks.NewHandler(t)
					c       = &Consumer{iter: iter, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
					payload = []byte("opaque payload")
					readErr = errors.New("iterator stopped")
				)
				iter.EXPECT().Next(mock.Anything).Return(msg, nil).Once()
				iter.EXPECT().Next(mock.Anything).Return(nil, readErr).Once()
				msg.EXPECT().Data().Return(payload).Once()
				handler.EXPECT().Handle(ctx, payload).Return(tc.handled, tc.handleErr).Once()
				if tc.setupMessage != nil {
					tc.setupMessage(msg)
				}

				err := c.Run(ctx, handler)

				assert.ErrorIs(t, err, readErr)
			})
		}
	})

	t.Run("propagates_iterator_error_without_calling_handler", func(t *testing.T) {
		t.Parallel()

		var (
			iter    = jetstreammocks.NewMessagesContext(t)
			handler = consumermocks.NewHandler(t)
			c       = &Consumer{iter: iter, log: slog.New(slog.NewTextHandler(io.Discard, nil))}
			wantErr = errors.New("read failed")
		)
		iter.EXPECT().Next(mock.Anything).Return(nil, wantErr).Once()

		err := c.Run(t.Context(), handler)

		assert.ErrorIs(t, err, wantErr)
	})
}

func TestConsumer_Close(t *testing.T) {
	t.Parallel()

	iter := jetstreammocks.NewMessagesContext(t)
	c := &Consumer{iter: iter}
	iter.EXPECT().Stop().Once()

	c.Close()
}
