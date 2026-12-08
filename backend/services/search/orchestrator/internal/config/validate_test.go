package config

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestValidate(t *testing.T) {
	t.Parallel()

	t.Run("max_deliver", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name       string
			maxDeliver int
			wantErr    bool
		}{
			{
				name:       "accepts_unlimited_delivery",
				maxDeliver: -1,
			},
			{
				name:       "accepts_one_attempt",
				maxDeliver: 1,
			},
			{
				name:    "rejects_zero_attempts",
				wantErr: true,
			},
			{
				name:       "rejects_other_negative_values",
				maxDeliver: -2,
				wantErr:    true,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				cfg := defaultTestConfig()
				cfg.NATS.Consumer.MaxDeliver = tc.maxDeliver

				err := validate(cfg)

				if tc.wantErr {
					assert.EqualError(t, err, "ORCHESTRATOR_NATS_CONSUMER_MAX_DELIVER must be -1 or at least 1")

					return
				}

				assert.NoError(t, err)
			})
		}
	})

	t.Run("timeout_relationships", func(t *testing.T) {
		t.Parallel()

		const budget = 4 * time.Second

		testCases := []struct {
			name      string
			configure func(*Config, time.Duration)
			wantErr   string
		}{
			{
				name: "storage_must_fit_inside_start_search",
				configure: func(cfg *Config, timeout time.Duration) {
					cfg.Storage.OperationTimeout = timeout
					cfg.Workflow.StartSearch.StartSearchTimeout = budget
				},
				wantErr: "ORCHESTRATOR_STORAGE_OPERATION_TIMEOUT must be less than ORCHESTRATOR_WORKFLOW_START_SEARCH_TIMEOUT",
			},
			{
				name: "storage_must_fit_inside_save_result",
				configure: func(cfg *Config, timeout time.Duration) {
					cfg.Storage.OperationTimeout = timeout
					cfg.Workflow.SaveResult.SaveResultTimeout = budget
				},
				wantErr: "ORCHESTRATOR_STORAGE_OPERATION_TIMEOUT must be less than ORCHESTRATOR_WORKFLOW_SAVE_RESULT_TIMEOUT",
			},
			{
				name: "publication_must_fit_inside_start_search",
				configure: func(cfg *Config, timeout time.Duration) {
					cfg.NATS.Publisher.PublishTimeout = timeout
					cfg.Workflow.StartSearch.StartSearchTimeout = budget
				},
				wantErr: "ORCHESTRATOR_NATS_PUBLISHER_PUBLISH_TIMEOUT must be less than ORCHESTRATOR_WORKFLOW_START_SEARCH_TIMEOUT",
			},
			{
				name: "search_must_outlive_start_search",
				configure: func(cfg *Config, timeout time.Duration) {
					cfg.Workflow.StartSearch.StartSearchTimeout = timeout
					cfg.UseCase.SearchLifetime = budget
				},
				wantErr: "ORCHESTRATOR_WORKFLOW_START_SEARCH_TIMEOUT must be less than ORCHESTRATOR_USECASE_SEARCH_LIFETIME",
			},
			{
				name: "save_result_must_finish_before_redelivery",
				configure: func(cfg *Config, timeout time.Duration) {
					cfg.Workflow.SaveResult.SaveResultTimeout = timeout
					cfg.NATS.Consumer.AckWait = budget
				},
				wantErr: "ORCHESTRATOR_WORKFLOW_SAVE_RESULT_TIMEOUT must be less than ORCHESTRATOR_NATS_CONSUMER_ACK_WAIT",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				boundaries := []struct {
					name    string
					timeout time.Duration
					wantErr bool
				}{
					{
						name:    "accepts_smaller_timeout",
						timeout: budget - time.Nanosecond,
					},
					{
						name:    "rejects_equal_timeout",
						timeout: budget,
						wantErr: true,
					},
					{
						name:    "rejects_larger_timeout",
						timeout: budget + time.Nanosecond,
						wantErr: true,
					},
				}

				for _, boundary := range boundaries {
					t.Run(boundary.name, func(t *testing.T) {
						t.Parallel()

						cfg := defaultTestConfig()
						tc.configure(&cfg, boundary.timeout)

						err := validate(cfg)

						if boundary.wantErr {
							assert.EqualError(t, err, tc.wantErr)

							return
						}

						assert.NoError(t, err)
					})
				}
			})
		}
	})

	t.Run("blocking_pool_covers_admitted_watches", func(t *testing.T) {
		t.Parallel()

		testCases := []struct {
			name     string
			poolSize int
			wantErr  bool
		}{
			{
				name:     "rejects_fewer_connections_than_slots",
				poolSize: 99,
				wantErr:  true,
			},
			{
				name:     "accepts_equal_number_of_connections",
				poolSize: 100,
			},
			{
				name:     "accepts_extra_connections",
				poolSize: 101,
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				t.Parallel()

				cfg := defaultTestConfig()
				cfg.Redis.BlockingPoolSize = tc.poolSize

				err := validate(cfg)

				if tc.wantErr {
					assert.EqualError(t, err, "ORCHESTRATOR_REDIS_BLOCKING_POOL_SIZE must be at least ORCHESTRATOR_GRPC_MAX_WATCH_SLOTS")

					return
				}

				assert.NoError(t, err)
			})
		}
	})
}
