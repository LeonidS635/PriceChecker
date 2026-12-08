package config

import (
	"os"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	api "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/api/grpc"
	natsconsumer "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/consumer/nats"
	natspublisher "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/publisher/nats"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage/redis"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/usecase"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/searchqueue"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

func clearConfigEnv(t *testing.T) {
	t.Helper()

	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		if strings.HasPrefix(name, "ORCHESTRATOR_") {
			// Setenv registers restoration of the original value before Unsetenv.
			t.Setenv(name, "")
			require.NoError(t, os.Unsetenv(name))
		}
	}
}

func setRequiredEnv(t *testing.T) {
	t.Helper()

	t.Setenv("ORCHESTRATOR_GRPC_CURSOR_SIGNING_KEY", "AAH+/w==")
	t.Setenv("ORCHESTRATOR_USECASE_ENABLED_SITES", "1,11")
	t.Setenv("ORCHESTRATOR_REDIS_URL", "redis://cache.example:6379/2")
	t.Setenv("ORCHESTRATOR_NATS_URL", "nats://queue.example:4222")
	t.Setenv("ORCHESTRATOR_NATS_CONSUMER_STREAM", "TEST_RESULTS")
}

func defaultTestConfig() Config {
	return Config{
		App: AppConfig{
			InitTimeout:     10 * time.Second,
			ShutdownTimeout: 10 * time.Second,
		},
		GRPC: GRPCConfig{
			Address: ":50052",
			Handler: api.Config{
				MaxWatchSlots:    100,
				CursorSigningKey: []byte{0, 1, 254, 255},
			},
		},
		Workflow: WorkflowConfig{
			StartSearch: workflow.StartSearchConfig{StartSearchTimeout: 10 * time.Second},
			SaveResult:  workflow.SaveResultConfig{SaveResultTimeout: 5 * time.Second},
		},
		UseCase: usecase.Config{
			MaxParts:         50,
			MaxPartNumberLen: 256,
			EnabledSites:     []sites.ID{sites.Aerobay, sites.SatAir},
			SearchLifetime:   2 * time.Hour,
		},
		Storage: storage.Config{OperationTimeout: 2 * time.Second},
		Redis: redis.Config{
			URL:              "redis://cache.example:6379/2",
			BlockingPoolSize: 100,
		},
		NATS: NATSConfig{
			URL: "nats://queue.example:4222",
			Publisher: natspublisher.Config{
				Subjects: map[sites.ID]string{
					sites.Aerobay: searchqueue.TaskSubject(sites.Aerobay),
					sites.SatAir:  searchqueue.TaskSubject(sites.SatAir),
				},
				PublishTimeout: 2 * time.Second,
			},
			Consumer: natsconsumer.Config{
				Stream:        "TEST_RESULTS",
				Subject:       searchqueue.ResultSubject,
				Durable:       "orchestrator-results",
				AckWait:       30 * time.Second,
				MaxDeliver:    -1,
				MaxAckPending: 16,
			},
		},
	}
}

func TestLoad(t *testing.T) {
	// Load reads process-wide environment variables, so these subtests must run sequentially.
	clearConfigEnv(t)

	t.Run("loads_defaults_and_builds_subjects_for_enabled_sites", func(t *testing.T) {
		setRequiredEnv(t)

		got, err := Load()

		require.NoError(t, err)
		assert.Equal(t, defaultTestConfig(), got)
	})

	t.Run("loads_environment_overrides", func(t *testing.T) {
		values := map[string]string{
			"APP_INIT_TIMEOUT":               "11s",
			"APP_SHUTDOWN_TIMEOUT":           "12s",
			"GRPC_ADDRESS":                   "127.0.0.1:50071",
			"GRPC_MAX_WATCH_SLOTS":           "6",
			"GRPC_CURSOR_SIGNING_KEY":        "c2Vjb25kLWtleQ==",
			"WORKFLOW_START_SEARCH_TIMEOUT":  "13s",
			"WORKFLOW_SAVE_RESULT_TIMEOUT":   "7s",
			"USECASE_MAX_PARTS":              "17",
			"USECASE_MAX_PART_NUMBER_LEN":    "128",
			"USECASE_ENABLED_SITES":          "14,1",
			"USECASE_SEARCH_LIFETIME":        "41s",
			"STORAGE_OPERATION_TIMEOUT":      "3s",
			"REDIS_URL":                      "rediss://other-cache.example:6380/3",
			"REDIS_BLOCKING_POOL_SIZE":       "8",
			"NATS_URL":                       "nats://other-queue.example:4223",
			"NATS_PUBLISHER_PUBLISH_TIMEOUT": "4s",
			"NATS_CONSUMER_STREAM":           "CUSTOM_RESULTS",
			"NATS_CONSUMER_DURABLE":          "custom-results",
			"NATS_CONSUMER_ACK_WAIT":         "19s",
			"NATS_CONSUMER_MAX_DELIVER":      "3",
			"NATS_CONSUMER_MAX_ACK_PENDING":  "23",
		}
		for name, value := range values {
			t.Setenv("ORCHESTRATOR_"+name, value)
		}
		want := Config{
			App: AppConfig{
				InitTimeout:     11 * time.Second,
				ShutdownTimeout: 12 * time.Second,
			},
			GRPC: GRPCConfig{
				Address: "127.0.0.1:50071",
				Handler: api.Config{
					MaxWatchSlots:    6,
					CursorSigningKey: []byte("second-key"),
				},
			},
			Workflow: WorkflowConfig{
				StartSearch: workflow.StartSearchConfig{StartSearchTimeout: 13 * time.Second},
				SaveResult:  workflow.SaveResultConfig{SaveResultTimeout: 7 * time.Second},
			},
			UseCase: usecase.Config{
				MaxParts:         17,
				MaxPartNumberLen: 128,
				EnabledSites:     []sites.ID{sites.Wencor, sites.Aerobay},
				SearchLifetime:   41 * time.Second,
			},
			Storage: storage.Config{OperationTimeout: 3 * time.Second},
			Redis: redis.Config{
				URL:              "rediss://other-cache.example:6380/3",
				BlockingPoolSize: 8,
			},
			NATS: NATSConfig{
				URL: "nats://other-queue.example:4223",
				Publisher: natspublisher.Config{
					Subjects: map[sites.ID]string{
						sites.Wencor:  searchqueue.TaskSubject(sites.Wencor),
						sites.Aerobay: searchqueue.TaskSubject(sites.Aerobay),
					},
					PublishTimeout: 4 * time.Second,
				},
				Consumer: natsconsumer.Config{
					Stream:        "CUSTOM_RESULTS",
					Subject:       searchqueue.ResultSubject,
					Durable:       "custom-results",
					AckWait:       19 * time.Second,
					MaxDeliver:    3,
					MaxAckPending: 23,
				},
			},
		}

		got, err := Load()

		require.NoError(t, err)
		assert.Equal(t, want, got)
	})

	t.Run("reports_all_missing_required_variables", func(t *testing.T) {
		got, err := Load()

		require.Error(t, err)
		assert.Equal(t, Config{}, got)
		for _, name := range []string{
			"GRPC_CURSOR_SIGNING_KEY",
			"USECASE_ENABLED_SITES",
			"REDIS_URL",
			"NATS_URL",
			"NATS_CONSUMER_STREAM",
		} {
			assert.ErrorContains(t, err, "ORCHESTRATOR_"+name+":")
		}
	})

	t.Run("discards_configuration_on_validation_error", func(t *testing.T) {
		setRequiredEnv(t)
		t.Setenv("ORCHESTRATOR_REDIS_BLOCKING_POOL_SIZE", "99")

		got, err := Load()

		assert.EqualError(t, err, "ORCHESTRATOR_REDIS_BLOCKING_POOL_SIZE must be at least ORCHESTRATOR_GRPC_MAX_WATCH_SLOTS")
		assert.Equal(t, Config{}, got)
	})

	t.Run("discards_configuration_on_field_error", func(t *testing.T) {
		testCases := []struct {
			name  string
			key   string
			value string
		}{
			{
				name:  "zero_watch_slots",
				key:   "GRPC_MAX_WATCH_SLOTS",
				value: "0",
			},
			{
				name:  "malformed_signing_key",
				key:   "GRPC_CURSOR_SIGNING_KEY",
				value: "not-base64",
			},
			{
				name:  "unsupported_site",
				key:   "USECASE_ENABLED_SITES",
				value: "15",
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				setRequiredEnv(t)
				t.Setenv("ORCHESTRATOR_"+tc.key, tc.value)

				got, err := Load()

				assert.ErrorContains(t, err, "ORCHESTRATOR_"+tc.key+":")
				assert.Equal(t, Config{}, got)
			})
		}
	})
}

func TestParseSiteID(t *testing.T) {
	t.Parallel()

	testCases := []struct {
		name  string
		value int
		want  sites.ID
	}{
		{
			name:  "returns_supported_site",
			value: 1,
			want:  sites.Aerobay,
		},
		{
			name: "rejects_zero",
		},
		{
			name:  "rejects_negative_id",
			value: -1,
		},
		{
			name:  "rejects_unsupported_site",
			value: 15,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := parseSiteID(tc.value)

			if tc.want == sites.Unknown {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tc.want, got)
		})
	}

	t.Run("rejects_value_that_wraps_to_supported_site", func(t *testing.T) {
		t.Parallel()

		if strconv.IntSize < 64 {
			t.Skip("requires an int wider than the uint32 site ID")
		}
		value := int64(1<<32) + int64(sites.Aerobay)

		got, err := parseSiteID(int(value))

		assert.Error(t, err)
		assert.Equal(t, sites.Unknown, got)
	})
}
