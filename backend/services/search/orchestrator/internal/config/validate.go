package config

import "fmt"

func validate(c Config) error {
	if c.NATS.Consumer.MaxDeliver != -1 && c.NATS.Consumer.MaxDeliver < 1 {
		return fmt.Errorf("%s_NATS_CONSUMER_MAX_DELIVER must be -1 or at least 1", envPrefix)
	}

	// Each short operation must fit inside the workflow budget.
	if c.Storage.OperationTimeout >= c.Workflow.StartSearch.StartSearchTimeout {
		return fmt.Errorf("%s_STORAGE_OPERATION_TIMEOUT must be less than %s_WORKFLOW_START_SEARCH_TIMEOUT", envPrefix, envPrefix)
	}

	if c.Storage.OperationTimeout >= c.Workflow.SaveResult.SaveResultTimeout {
		return fmt.Errorf("%s_STORAGE_OPERATION_TIMEOUT must be less than %s_WORKFLOW_SAVE_RESULT_TIMEOUT", envPrefix, envPrefix)
	}

	if c.NATS.Publisher.PublishTimeout >= c.Workflow.StartSearch.StartSearchTimeout {
		return fmt.Errorf("%s_NATS_PUBLISHER_PUBLISH_TIMEOUT must be less than %s_WORKFLOW_START_SEARCH_TIMEOUT", envPrefix, envPrefix)
	}

	// Search state must outlive the full startup budget, including publication.
	if c.Workflow.StartSearch.StartSearchTimeout >= c.UseCase.SearchLifetime {
		return fmt.Errorf("%s_WORKFLOW_START_SEARCH_TIMEOUT must be less than %s_USECASE_SEARCH_LIFETIME", envPrefix, envPrefix)
	}

	// Leave time to acknowledge a processed result before broker redelivery.
	if c.Workflow.SaveResult.SaveResultTimeout >= c.NATS.Consumer.AckWait {
		return fmt.Errorf("%s_WORKFLOW_SAVE_RESULT_TIMEOUT must be less than %s_NATS_CONSUMER_ACK_WAIT", envPrefix, envPrefix)
	}

	// Every admitted watch must have a connection available for blocking reads.
	if c.Redis.BlockingPoolSize < c.GRPC.Handler.MaxWatchSlots {
		return fmt.Errorf("%s_REDIS_BLOCKING_POOL_SIZE must be at least %s_GRPC_MAX_WATCH_SLOTS", envPrefix, envPrefix)
	}

	return nil
}
