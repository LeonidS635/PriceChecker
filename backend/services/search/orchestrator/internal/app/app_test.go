package app

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"testing"
	"testing/synctest"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/test/bufconn"

	grpcadapter "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/api/grpc"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/config"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/consumer"
	consumermocks "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/mocks/queue/consumer"
)

type requestIDKey struct{}

func newTestApp(t *testing.T, source consumer.ResultSource) *App {
	t.Helper()

	var (
		log      = slog.New(slog.NewTextHandler(io.Discard, nil))
		listener = bufconn.Listen(1024)
		srv      = &server{
			listener: listener,
			grpc:     grpc.NewServer(),
			handler:  grpcadapter.New(nil, nil, nil, grpcadapter.Config{}, log),
		}
	)
	t.Cleanup(srv.stop)
	t.Cleanup(srv.handler.StopWatches)
	t.Cleanup(func() { assert.NoError(t, listener.Close()) })

	return &App{
		cfg:  config.Config{App: config.AppConfig{ShutdownTimeout: 7 * time.Second}},
		srv:  srv,
		cons: consumer.New(source, nil, log),
		log:  log,
	}
}

func TestApp_Run(t *testing.T) {
	t.Parallel()

	t.Run("stops_server_when_consumer_exits", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name        string
			consumerErr error
			cleanupErr  error
		}{
			{
				name: "consumer_returns_success",
			},
			{
				name:        "preserves_consumer_and_cleanup_errors",
				consumerErr: errors.New("consumer failed"),
				cleanupErr:  errors.New("cleanup failed"),
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				// synctest forbids t.Parallel inside its bubble.
				synctest.Test(t, func(t *testing.T) {
					var (
						source = consumermocks.NewResultSource(t)
						a      = newTestApp(t, source)
						closed bool
					)
					source.EXPECT().Run(mock.Anything, a.cons).Return(tc.consumerErr).Once()
					a.cleanup.Add(func() error {
						closed = true
						return tc.cleanupErr
					})

					err := a.Run(t.Context())

					if tc.consumerErr != nil {
						assert.ErrorIs(t, err, tc.consumerErr)
						assert.ErrorIs(t, err, tc.cleanupErr)
					} else {
						assert.NoError(t, err)
					}
					assert.True(t, closed)
				})
			})
		}
	})

	t.Run("cancels_consumer_and_keeps_its_error_when_server_stops", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			var (
				source      = consumermocks.NewResultSource(t)
				a           = newTestApp(t, source)
				consumerErr = errors.New("consumer failed during shutdown")
				returned    = make(chan error, 1)
				consumerCtx context.Context
			)
			source.EXPECT().Run(mock.Anything, a.cons).
				RunAndReturn(func(ctx context.Context, _ consumer.Handler) error {
					consumerCtx = ctx
					<-ctx.Done()
					return consumerErr
				}).Once()

			go func() { returned <- a.Run(t.Context()) }()
			synctest.Wait()
			a.srv.stop()
			err := <-returned

			assert.ErrorIs(t, err, consumerErr)
			require.NotNil(t, consumerCtx)
			assert.ErrorIs(t, consumerCtx.Err(), context.Canceled)
		})
	})

	t.Run("stops_components_and_cleans_up_when_caller_cancels", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			var (
				source      = consumermocks.NewResultSource(t)
				a           = newTestApp(t, source)
				returned    = make(chan error, 1)
				consumerCtx context.Context
				closed      bool
			)
			ctx, cancel := context.WithCancel(context.WithValue(t.Context(), requestIDKey{}, "run-request"))
			defer cancel()
			source.EXPECT().Run(mock.Anything, a.cons).
				RunAndReturn(func(ctx context.Context, _ consumer.Handler) error {
					consumerCtx = ctx
					<-ctx.Done()
					return ctx.Err()
				}).Once()
			a.cleanup.Add(func() error {
				closed = true
				return nil
			})

			go func() { returned <- a.Run(ctx) }()
			synctest.Wait()

			require.NotNil(t, consumerCtx)
			assert.Equal(t, "run-request", consumerCtx.Value(requestIDKey{}))
			assert.Empty(t, returned)

			cancel()
			err := <-returned

			assert.ErrorIs(t, err, context.Canceled)
			assert.True(t, closed)
		})
	})

	t.Run("bounds_shutdown_when_consumer_ignores_cancellation", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			var (
				source   = consumermocks.NewResultSource(t)
				a        = newTestApp(t, source)
				release  = make(chan struct{})
				returned = make(chan error, 1)
			)
			defer close(release)
			ctx, cancel := context.WithCancel(t.Context())
			defer cancel()
			source.EXPECT().Run(mock.Anything, a.cons).
				RunAndReturn(func(ctx context.Context, _ consumer.Handler) error {
					<-release
					return ctx.Err()
				}).Once()

			go func() { returned <- a.Run(ctx) }()
			synctest.Wait()
			start := time.Now()
			cancel()
			err := <-returned

			assert.ErrorIs(t, err, context.Canceled)
			assert.ErrorIs(t, err, context.DeadlineExceeded)
			assert.Equal(t, a.cfg.App.ShutdownTimeout, time.Since(start))
		})
	})
}

func TestApp_Shutdown(t *testing.T) {
	t.Parallel()

	t.Run("waits_for_both_components_before_cleanup", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			var (
				a            = newTestApp(t, nil)
				serverDone   = make(chan error)
				consumerDone = make(chan error)
				returned     = make(chan error, 1)
				serverErr    = errors.New("server failed")
				consumerErr  = errors.New("consumer failed")
				cleanupErr   = errors.New("cleanup failed")
				closed       bool
			)
			a.cleanup.Add(func() error {
				closed = true
				return cleanupErr
			})

			go func() { returned <- a.shutdown(serverDone, consumerDone) }()
			synctest.Wait()

			assert.False(t, closed)
			assert.Empty(t, returned)

			serverDone <- serverErr
			synctest.Wait()

			assert.False(t, closed)
			assert.Empty(t, returned)

			consumerDone <- consumerErr
			err := <-returned

			assert.ErrorIs(t, err, serverErr)
			assert.ErrorIs(t, err, consumerErr)
			assert.ErrorIs(t, err, cleanupErr)
			assert.True(t, closed)
		})
	})

	t.Run("shares_one_budget_between_waiting_and_cleanup", func(t *testing.T) {
		t.Parallel()

		synctest.Test(t, func(t *testing.T) {
			var (
				a              = newTestApp(t, nil)
				serverDone     = make(chan error)
				consumerDone   = make(chan error)
				releaseCleanup = make(chan struct{})
				start          = time.Now()
				closing        bool
			)
			close(consumerDone)
			defer close(releaseCleanup)
			a.cleanup.Add(func() error {
				closing = true
				<-releaseCleanup
				return nil
			})
			go func() {
				<-time.After(time.Second)
				serverDone <- nil
			}()

			err := a.shutdown(serverDone, consumerDone)
			synctest.Wait()

			assert.ErrorIs(t, err, context.DeadlineExceeded)
			assert.True(t, closing)
			assert.Equal(t, a.cfg.App.ShutdownTimeout, time.Since(start))
		})
	})
}

func TestApp_CloseResources(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		var (
			a        = &App{}
			release  = make(chan struct{})
			returned = make(chan error, 1)
			closing  bool
		)
		defer close(release)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		a.cleanup.Add(func() error {
			closing = true
			<-release
			return nil
		})

		go func() { returned <- a.closeResources(ctx) }()
		synctest.Wait()

		assert.True(t, closing)
		assert.Empty(t, returned)

		cancel()
		err := <-returned

		assert.ErrorIs(t, err, context.Canceled)
	})
}
