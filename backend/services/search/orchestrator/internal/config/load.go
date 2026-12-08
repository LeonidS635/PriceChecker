package config

import (
	"encoding/base64"
	"fmt"
	"time"

	api "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/api/grpc"
	natsconsumer "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/consumer/nats"
	natspublisher "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/publisher/nats"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage/redis"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/usecase"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/envcfg"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/searchqueue"
	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

const envPrefix = "ORCHESTRATOR"

func Load() (Config, error) {
	e := envcfg.New(envPrefix)

	cfg := Config{
		App: AppConfig{
			InitTimeout:     e.Get("APP_INIT_TIMEOUT", 10*time.Second, envcfg.Min(time.Millisecond)),
			ShutdownTimeout: e.Get("APP_SHUTDOWN_TIMEOUT", 10*time.Second, envcfg.Min(time.Millisecond)),
		},
		GRPC: GRPCConfig{
			Address: e.Get("GRPC_ADDRESS", ":50052", envcfg.NotEmpty()),
			Handler: api.Config{
				MaxWatchSlots:    e.Get("GRPC_MAX_WATCH_SLOTS", 100, envcfg.Min(1)),
				CursorSigningKey: e.RequiredAs("GRPC_CURSOR_SIGNING_KEY", parseCursorSigningKey),
			},
		},
		Workflow: WorkflowConfig{
			StartSearch: workflow.StartSearchConfig{
				StartSearchTimeout: e.Get("WORKFLOW_START_SEARCH_TIMEOUT", 10*time.Second, envcfg.Min(time.Millisecond)),
			},
			SaveResult: workflow.SaveResultConfig{
				SaveResultTimeout: e.Get("WORKFLOW_SAVE_RESULT_TIMEOUT", 5*time.Second, envcfg.Min(time.Millisecond)),
			},
		},
		UseCase: usecase.Config{
			MaxParts:         e.Get("USECASE_MAX_PARTS", 50, envcfg.Min(1)),
			MaxPartNumberLen: e.Get("USECASE_MAX_PART_NUMBER_LEN", 256, envcfg.Min(1)),
			EnabledSites:     e.RequiredAs("USECASE_ENABLED_SITES", envcfg.Map(parseSiteID), envcfg.Unique[int]()),
			SearchLifetime:   e.Get("USECASE_SEARCH_LIFETIME", 2*time.Hour, envcfg.Min(time.Millisecond)),
		},
		Storage: storage.Config{
			OperationTimeout: e.Get("STORAGE_OPERATION_TIMEOUT", 2*time.Second, envcfg.Min(time.Millisecond)),
		},
		Redis: redis.Config{
			URL:              e.Required[string]("REDIS_URL"),
			BlockingPoolSize: e.Get("REDIS_BLOCKING_POOL_SIZE", 100, envcfg.Min(1)),
		},
		NATS: NATSConfig{
			URL: e.Required[string]("NATS_URL"),
			Publisher: natspublisher.Config{
				PublishTimeout: e.Get("NATS_PUBLISHER_PUBLISH_TIMEOUT", 2*time.Second, envcfg.Min(time.Millisecond)),
			},
			Consumer: natsconsumer.Config{
				Stream:        e.Required[string]("NATS_CONSUMER_STREAM"),
				Subject:       searchqueue.ResultSubject,
				Durable:       e.Get("NATS_CONSUMER_DURABLE", "orchestrator-results", envcfg.NotEmpty()),
				AckWait:       e.Get("NATS_CONSUMER_ACK_WAIT", 30*time.Second, envcfg.Min(time.Millisecond)),
				MaxDeliver:    e.Get("NATS_CONSUMER_MAX_DELIVER", -1),
				MaxAckPending: e.Get("NATS_CONSUMER_MAX_ACK_PENDING", 16, envcfg.Min(1)),
			},
		},
	}

	if err := e.Err(); err != nil {
		return Config{}, err
	}

	cfg.NATS.Publisher.Subjects = make(map[sites.ID]string, len(cfg.UseCase.EnabledSites))
	for _, site := range cfg.UseCase.EnabledSites {
		cfg.NATS.Publisher.Subjects[site] = searchqueue.TaskSubject(site)
	}

	if err := validate(cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func parseCursorSigningKey(value string) ([]byte, error) {
	key, err := base64.StdEncoding.Strict().DecodeString(value)
	if err != nil {
		return nil, fmt.Errorf("must be a Base64-encoded signing key")
	}

	return key, nil
}

func parseSiteID(value int) (sites.ID, error) {
	id := sites.ID(value)
	// Reject values that wrap when converted to a uint32 site ID.
	if int(id) != value || !id.IsValid() {
		return 0, fmt.Errorf("invalid site ID %d", value)
	}

	return id, nil
}
