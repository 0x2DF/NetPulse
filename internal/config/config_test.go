package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadUsesDefaults(t *testing.T) {
	t.Setenv("NETPULSE_ENV", "")
	t.Setenv("NETPULSE_HTTP_ADDR", "")
	t.Setenv("NETPULSE_DATABASE_URL", "")
	t.Setenv("NETPULSE_SHUTDOWN_TIMEOUT_SECONDS", "")
	t.Setenv("NETPULSE_CHECK_TIMEOUT_SECONDS", "")
	t.Setenv("NETPULSE_WORKER_COUNT", "")
	t.Setenv("NETPULSE_FAILURE_THRESHOLD", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.Environment != defaultEnvironment {
		t.Fatalf("Environment = %q, want %q", cfg.Environment, defaultEnvironment)
	}
	if cfg.HTTPAddr != defaultHTTPAddr {
		t.Fatalf("HTTPAddr = %q, want %q", cfg.HTTPAddr, defaultHTTPAddr)
	}
	if cfg.DatabaseURL != defaultDatabaseURL {
		t.Fatalf("DatabaseURL = %q, want %q", cfg.DatabaseURL, defaultDatabaseURL)
	}
	if cfg.ShutdownTimeout != defaultShutdownTimeout {
		t.Fatalf("ShutdownTimeout = %v, want %v", cfg.ShutdownTimeout, defaultShutdownTimeout)
	}
	if cfg.CheckTimeout != defaultCheckTimeout {
		t.Fatalf("CheckTimeout = %v, want %v", cfg.CheckTimeout, defaultCheckTimeout)
	}
	if cfg.WorkerCount != defaultWorkerCount {
		t.Fatalf("WorkerCount = %d, want %d", cfg.WorkerCount, defaultWorkerCount)
	}
	if cfg.FailureThreshold != defaultFailureThreshold {
		t.Fatalf("FailureThreshold = %d, want %d", cfg.FailureThreshold, defaultFailureThreshold)
	}
}

func TestLoadReadsEnvironment(t *testing.T) {
	t.Setenv("NETPULSE_ENV", "test")
	t.Setenv("NETPULSE_HTTP_ADDR", ":9090")
	t.Setenv("NETPULSE_DATABASE_URL", "postgresql://user:pass@db:5432/app?sslmode=disable")
	t.Setenv("NETPULSE_SHUTDOWN_TIMEOUT_SECONDS", "10")
	t.Setenv("NETPULSE_CHECK_TIMEOUT_SECONDS", "2")
	t.Setenv("NETPULSE_WORKER_COUNT", "8")
	t.Setenv("NETPULSE_FAILURE_THRESHOLD", "5")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.Environment != "test" || cfg.HTTPAddr != ":9090" {
		t.Fatalf("Load() did not read basic environment values: %+v", cfg)
	}
	if cfg.ShutdownTimeout != 10*time.Second || cfg.CheckTimeout != 2*time.Second {
		t.Fatalf("Load() did not parse durations: %+v", cfg)
	}
	if cfg.WorkerCount != 8 || cfg.FailureThreshold != 5 {
		t.Fatalf("Load() did not parse integers: %+v", cfg)
	}
}

func TestLoadRejectsInvalidConfig(t *testing.T) {
	t.Setenv("NETPULSE_DATABASE_URL", "http://localhost/netpulse")
	t.Setenv("NETPULSE_WORKER_COUNT", "0")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() returned nil error for invalid configuration")
	}

	message := err.Error()
	for _, want := range []string{"NETPULSE_DATABASE_URL", "NETPULSE_WORKER_COUNT"} {
		if !strings.Contains(message, want) {
			t.Fatalf("error %q does not mention %q", message, want)
		}
	}
}

func TestLoadRejectsNonIntegerValues(t *testing.T) {
	t.Setenv("NETPULSE_CHECK_TIMEOUT_SECONDS", "soon")

	_, err := Load()
	if err == nil {
		t.Fatal("Load() returned nil error for non-integer timeout")
	}
	if !strings.Contains(err.Error(), "NETPULSE_CHECK_TIMEOUT_SECONDS") {
		t.Fatalf("error %q does not mention NETPULSE_CHECK_TIMEOUT_SECONDS", err.Error())
	}
}
