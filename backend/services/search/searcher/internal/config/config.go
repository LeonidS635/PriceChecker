package config

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/LeonidS635/PriceChecker/backend/services/search/pkg/sites"
)

const (
	envSiteID             = "SEARCHER_SITE_ID"
	envSessionManagerAddr = "SEARCHER_SESSION_MANAGER_ADDR"
	envNATSURL            = "SEARCHER_NATS_URL"
	envNATSTaskStream     = "SEARCHER_NATS_TASK_STREAM"
	envNATSTaskSubject    = "SEARCHER_NATS_TASK_SUBJECT"
	envNATSDurable        = "SEARCHER_NATS_DURABLE"
	envNATSResultSubject  = "SEARCHER_NATS_RESULT_SUBJECT"
	envNATSMaxDeliver     = "SEARCHER_NATS_MAX_DELIVER"
	envNATSAckWait        = "SEARCHER_NATS_ACK_WAIT"
	envMaxAttempts        = "SEARCHER_MAX_ATTEMPTS"
	envShutdownTimeout    = "SEARCHER_SHUTDOWN_TIMEOUT"
	envTaskTimeout        = "SEARCHER_TASK_TIMEOUT"

	defaultMaxAttempts     = 2
	defaultMaxDeliver      = 5
	defaultShutdownTimeout = 10 * time.Second
	defaultTaskTimeout     = 2 * time.Minute
	defaultAckWait         = defaultTaskTimeout + 30*time.Second
)

type Config struct {
	Runtime        Runtime
	SessionManager SessionManager
	NATS           NATS
	Search         Search
}

type Runtime struct {
	ShutdownTimeout time.Duration
}

type SessionManager struct {
	Addr string
}

type NATS struct {
	URL       string
	Consumer  NATSConsumer
	Publisher NATSPublisher
}

type NATSConsumer struct {
	Stream     string
	Subject    string
	Durable    string
	MaxDeliver int
	AckWait    time.Duration
}

type NATSPublisher struct {
	Subject string
}

type Search struct {
	SiteID      sites.ID
	MaxAttempts int
	TaskTimeout time.Duration
}

func Load() (Config, error) {
	siteID, err := parseSiteID(os.Getenv(envSiteID))
	if err != nil {
		return Config{}, err
	}

	maxAttempts, err := parseInt(envMaxAttempts, os.Getenv(envMaxAttempts), defaultMaxAttempts)
	if err != nil {
		return Config{}, err
	}

	maxDeliver, err := parseInt(envNATSMaxDeliver, os.Getenv(envNATSMaxDeliver), defaultMaxDeliver)
	if err != nil {
		return Config{}, err
	}

	shutdownTimeout, err := parseDuration(envShutdownTimeout, os.Getenv(envShutdownTimeout), defaultShutdownTimeout)
	if err != nil {
		return Config{}, err
	}

	taskTimeout, err := parseDuration(envTaskTimeout, os.Getenv(envTaskTimeout), defaultTaskTimeout)
	if err != nil {
		return Config{}, err
	}

	ackWait, err := parseDuration(envNATSAckWait, os.Getenv(envNATSAckWait), defaultAckWait)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Runtime: Runtime{
			ShutdownTimeout: shutdownTimeout,
		},
		SessionManager: SessionManager{
			Addr: os.Getenv(envSessionManagerAddr),
		},
		NATS: NATS{
			URL: os.Getenv(envNATSURL),
			Consumer: NATSConsumer{
				Stream:     os.Getenv(envNATSTaskStream),
				Subject:    os.Getenv(envNATSTaskSubject),
				Durable:    os.Getenv(envNATSDurable),
				MaxDeliver: maxDeliver,
				AckWait:    ackWait,
			},
			Publisher: NATSPublisher{
				Subject: os.Getenv(envNATSResultSubject),
			},
		},
		Search: Search{
			SiteID:      siteID,
			MaxAttempts: maxAttempts,
			TaskTimeout: taskTimeout,
		},
	}

	if err := cfg.validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) validate() error {
	for _, item := range []struct {
		env   string
		value string
	}{
		{envSessionManagerAddr, c.SessionManager.Addr},
		{envNATSURL, c.NATS.URL},
		{envNATSTaskStream, c.NATS.Consumer.Stream},
		{envNATSTaskSubject, c.NATS.Consumer.Subject},
		{envNATSDurable, c.NATS.Consumer.Durable},
		{envNATSResultSubject, c.NATS.Publisher.Subject},
	} {
		if item.value == "" {
			return fmt.Errorf("%s must not be empty", item.env)
		}
	}

	if c.Search.MaxAttempts < 1 {
		return fmt.Errorf("%s must be >= 1", envMaxAttempts)
	}

	if c.NATS.Consumer.MaxDeliver < 1 {
		return fmt.Errorf("%s must be >= 1", envNATSMaxDeliver)
	}

	if c.Runtime.ShutdownTimeout <= 0 {
		return fmt.Errorf("%s must be a positive duration", envShutdownTimeout)
	}

	if c.Search.TaskTimeout <= 0 {
		return fmt.Errorf("%s must be a positive duration", envTaskTimeout)
	}

	if c.NATS.Consumer.AckWait <= 0 {
		return fmt.Errorf("%s must be a positive duration", envNATSAckWait)
	}

	if c.NATS.Consumer.AckWait <= c.Search.TaskTimeout {
		return fmt.Errorf("%s must be greater than %s", envNATSAckWait, envTaskTimeout)
	}

	return nil
}

func parseSiteID(value string) (sites.ID, error) {
	if value == "" {
		return 0, fmt.Errorf("%s must not be empty", envSiteID)
	}

	n, err := strconv.ParseUint(value, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", envSiteID, value, err)
	}

	id := sites.ID(n)
	if !id.IsValid() {
		return 0, fmt.Errorf("unsupported %s %q", envSiteID, value)
	}

	return id, nil
}

func parseDuration(env, value string, def time.Duration) (time.Duration, error) {
	if value == "" {
		return def, nil
	}

	d, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", env, value, err)
	}

	return d, nil
}

func parseInt(env, value string, def int) (int, error) {
	if value == "" {
		return def, nil
	}

	n, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s %q: %w", env, value, err)
	}

	return n, nil
}
