package config

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultEnvironment        = "development"
	defaultHTTPAddr           = ":8080"
	defaultDatabaseURL        = "postgres://netpulse:netpulse@localhost:5432/netpulse?sslmode=disable"
	defaultShutdownTimeout    = 30 * time.Second
	defaultCheckTimeout       = 5 * time.Second
	defaultWorkerCount        = 4
	defaultFailureThreshold   = 3
	minWorkerCount            = 1
	minFailureThreshold       = 1
	minPositiveTimeoutSeconds = 1
)

type Config struct {
	Environment      string
	HTTPAddr         string
	DatabaseURL      string
	ShutdownTimeout  time.Duration
	CheckTimeout     time.Duration
	WorkerCount      int
	FailureThreshold int
}

func Load() (Config, error) {
	cfg := Config{
		Environment:      getEnv("NETPULSE_ENV", defaultEnvironment),
		HTTPAddr:         getEnv("NETPULSE_HTTP_ADDR", defaultHTTPAddr),
		DatabaseURL:      getEnv("NETPULSE_DATABASE_URL", defaultDatabaseURL),
		ShutdownTimeout:  defaultShutdownTimeout,
		CheckTimeout:     defaultCheckTimeout,
		WorkerCount:      defaultWorkerCount,
		FailureThreshold: defaultFailureThreshold,
	}

	var err error
	if cfg.ShutdownTimeout, err = getDurationSeconds("NETPULSE_SHUTDOWN_TIMEOUT_SECONDS", defaultShutdownTimeout); err != nil {
		return Config{}, err
	}
	if cfg.CheckTimeout, err = getDurationSeconds("NETPULSE_CHECK_TIMEOUT_SECONDS", defaultCheckTimeout); err != nil {
		return Config{}, err
	}
	if cfg.WorkerCount, err = getInt("NETPULSE_WORKER_COUNT", defaultWorkerCount); err != nil {
		return Config{}, err
	}
	if cfg.FailureThreshold, err = getInt("NETPULSE_FAILURE_THRESHOLD", defaultFailureThreshold); err != nil {
		return Config{}, err
	}

	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func (c Config) Validate() error {
	var problems []string

	if strings.TrimSpace(c.Environment) == "" {
		problems = append(problems, "NETPULSE_ENV must not be empty")
	}
	if strings.TrimSpace(c.HTTPAddr) == "" {
		problems = append(problems, "NETPULSE_HTTP_ADDR must not be empty")
	}
	if err := validatePostgresURL(c.DatabaseURL); err != nil {
		problems = append(problems, fmt.Sprintf("NETPULSE_DATABASE_URL is invalid: %v", err))
	}
	if c.ShutdownTimeout < minPositiveTimeoutSeconds*time.Second {
		problems = append(problems, "NETPULSE_SHUTDOWN_TIMEOUT_SECONDS must be at least 1")
	}
	if c.CheckTimeout < minPositiveTimeoutSeconds*time.Second {
		problems = append(problems, "NETPULSE_CHECK_TIMEOUT_SECONDS must be at least 1")
	}
	if c.WorkerCount < minWorkerCount {
		problems = append(problems, "NETPULSE_WORKER_COUNT must be at least 1")
	}
	if c.FailureThreshold < minFailureThreshold {
		problems = append(problems, "NETPULSE_FAILURE_THRESHOLD must be at least 1")
	}

	if len(problems) > 0 {
		return errors.New(strings.Join(problems, "; "))
	}

	return nil
}

func getEnv(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func getInt(key string, fallback int) (int, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer", key)
	}

	return parsed, nil
}

func getDurationSeconds(key string, fallback time.Duration) (time.Duration, error) {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback, nil
	}

	seconds, err := strconv.Atoi(value)
	if err != nil {
		return 0, fmt.Errorf("%s must be an integer number of seconds", key)
	}

	return time.Duration(seconds) * time.Second, nil
}

func validatePostgresURL(raw string) error {
	parsed, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return err
	}
	if parsed.Scheme != "postgres" && parsed.Scheme != "postgresql" {
		return errors.New("scheme must be postgres or postgresql")
	}
	if parsed.Host == "" {
		return errors.New("host is required")
	}
	if strings.Trim(parsed.Path, "/") == "" {
		return errors.New("database name is required")
	}

	return nil
}
