package config

import (
	"time"

	api "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/api/grpc"
	natsconsumer "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/consumer/nats"
	natspublisher "github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/queue/publisher/nats"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/storage/redis"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/usecase"
	"github.com/LeonidS635/PriceChecker/backend/services/search/orchestrator/internal/workflow"
)

type Config struct {
	App      AppConfig
	GRPC     GRPCConfig
	Workflow WorkflowConfig
	UseCase  usecase.Config
	Storage  storage.Config
	Redis    redis.Config
	NATS     NATSConfig
}

type AppConfig struct {
	InitTimeout     time.Duration
	ShutdownTimeout time.Duration
}

type GRPCConfig struct {
	Address string
	Handler api.Config
}

type WorkflowConfig struct {
	StartSearch workflow.StartSearchConfig
	SaveResult  workflow.SaveResultConfig
}

type NATSConfig struct {
	URL       string
	Publisher natspublisher.Config
	Consumer  natsconsumer.Config
}
