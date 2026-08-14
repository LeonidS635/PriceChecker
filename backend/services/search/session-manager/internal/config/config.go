package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

const (
	envGRPCAddr          = "SESSION_MANAGER_GRPC_ADDR"
	envShutdownTimeout   = "SESSION_MANAGER_SHUTDOWN_TIMEOUT"
	envCookieTTL         = "SESSION_MANAGER_COOKIE_TTL"
	envHTTPTimeout       = "SESSION_MANAGER_HTTP_TIMEOUT"
	envEnsureMaxAttempts = "SESSION_MANAGER_ENSURE_MAX_ATTEMPTS"
	envEnsureRetryPause  = "SESSION_MANAGER_ENSURE_RETRY_PAUSE"
	envLoginBudget       = "SESSION_MANAGER_LOGIN_BUDGET"
	envAuthFailTTL       = "SESSION_MANAGER_AUTHFAIL_TTL"

	defaultGRPCAddr          = ":50051"
	defaultShutdownTimeout   = 10 * time.Second
	defaultCookieTTL         = 4 * time.Hour
	defaultHTTPTimeout       = 60 * time.Second
	defaultEnsureMaxAttempts = 2
	defaultEnsureRetryPause  = 500 * time.Millisecond
	defaultLoginBudget       = 5 * time.Minute
	defaultAuthFailTTL       = 15 * time.Minute
)

type Config struct {
	Server  Server
	Storage Storage
	HTTP    HTTP
	Ensure  Ensure
}

type Server struct {
	GRPCAddr        string
	ShutdownTimeout time.Duration
}

type Storage struct {
	CookieTTL   time.Duration
	AuthFailTTL time.Duration
}

type HTTP struct {
	Timeout time.Duration
}

type Ensure struct {
	MaxAttempts int
	RetryPause  time.Duration
	LoginBudget time.Duration
}

func Load() (Config, error) {
	grpcAddr := os.Getenv(envGRPCAddr)
	if grpcAddr == "" {
		grpcAddr = defaultGRPCAddr
	}

	shutdownTimeout, err := parseDuration(envShutdownTimeout, os.Getenv(envShutdownTimeout), defaultShutdownTimeout)
	if err != nil {
		return Config{}, err
	}
	cookieTTL, err := parseDuration(envCookieTTL, os.Getenv(envCookieTTL), defaultCookieTTL)
	if err != nil {
		return Config{}, err
	}
	httpTimeout, err := parseDuration(envHTTPTimeout, os.Getenv(envHTTPTimeout), defaultHTTPTimeout)
	if err != nil {
		return Config{}, err
	}
	maxAttempts, err := parseInt(envEnsureMaxAttempts, os.Getenv(envEnsureMaxAttempts), defaultEnsureMaxAttempts)
	if err != nil {
		return Config{}, err
	}
	retryPause, err := parseDuration(envEnsureRetryPause, os.Getenv(envEnsureRetryPause), defaultEnsureRetryPause)
	if err != nil {
		return Config{}, err
	}
	loginBudget, err := parseDuration(envLoginBudget, os.Getenv(envLoginBudget), defaultLoginBudget)
	if err != nil {
		return Config{}, err
	}
	authFailTTL, err := parseDuration(envAuthFailTTL, os.Getenv(envAuthFailTTL), defaultAuthFailTTL)
	if err != nil {
		return Config{}, err
	}

	cfg := Config{
		Server: Server{
			GRPCAddr:        grpcAddr,
			ShutdownTimeout: shutdownTimeout,
		},
		Storage: Storage{
			CookieTTL:   cookieTTL,
			AuthFailTTL: authFailTTL,
		},
		HTTP: HTTP{
			Timeout: httpTimeout,
		},
		Ensure: Ensure{
			MaxAttempts: maxAttempts,
			RetryPause:  retryPause,
			LoginBudget: loginBudget,
		},
	}
	if err := cfg.validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) validate() error {
	if c.Server.GRPCAddr == "" {
		return fmt.Errorf("%s must not be empty", envGRPCAddr)
	}
	for _, item := range []struct {
		env string
		d   time.Duration
	}{
		{envShutdownTimeout, c.Server.ShutdownTimeout},
		{envCookieTTL, c.Storage.CookieTTL},
		{envHTTPTimeout, c.HTTP.Timeout},
		{envEnsureRetryPause, c.Ensure.RetryPause},
		{envLoginBudget, c.Ensure.LoginBudget},
		{envAuthFailTTL, c.Storage.AuthFailTTL},
	} {
		if item.d <= 0 {
			return fmt.Errorf("%s must be a positive duration", item.env)
		}
	}
	if c.Ensure.MaxAttempts < 1 {
		return fmt.Errorf("%s must be >= 1", envEnsureMaxAttempts)
	}
	return nil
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
