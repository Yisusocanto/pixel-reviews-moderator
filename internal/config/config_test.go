package config

import (
	"log/slog"
	"testing"
)

func TestLoad_DefaultsAndOverrides(t *testing.T) {
	t.Setenv("MODERATION_SERVICE_KEY", "test-secret")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg.WorkerConcurrency != 3 {
		t.Fatalf("expected default WorkerConcurrency=3, got %d", cfg.WorkerConcurrency)
	}
	if cfg.LogLevel != slog.LevelInfo {
		t.Fatalf("expected default LogLevel=info, got %v", cfg.LogLevel)
	}
	if cfg.LogFormat != "text" {
		t.Fatalf("expected default LogFormat=text, got %q", cfg.LogFormat)
	}

	t.Setenv("WORKER_CONCURRENCY", "8")
	t.Setenv("LOG_LEVEL", "debug")
	t.Setenv("LOG_FORMAT", "json")

	cfg, err = Load()
	if err != nil {
		t.Fatalf("unexpected error on overrides: %v", err)
	}
	if cfg.WorkerConcurrency != 8 {
		t.Fatalf("expected WorkerConcurrency=8, got %d", cfg.WorkerConcurrency)
	}
	if cfg.LogLevel != slog.LevelDebug {
		t.Fatalf("expected LogLevel=debug, got %v", cfg.LogLevel)
	}
	if cfg.LogFormat != "json" {
		t.Fatalf("expected LogFormat=json, got %q", cfg.LogFormat)
	}
}

func TestLoad_InvalidValues(t *testing.T) {
	cases := []struct {
		name string
		env  map[string]string
	}{
		{"zero workers", map[string]string{"WORKER_CONCURRENCY": "0"}},
		{"non-numeric workers", map[string]string{"WORKER_CONCURRENCY": "abc"}},
		{"invalid log level", map[string]string{"LOG_LEVEL": "verbose"}},
		{"invalid log format", map[string]string{"LOG_FORMAT": "xml"}},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("MODERATION_SERVICE_KEY", "test-secret")
			for k, v := range tc.env {
				t.Setenv(k, v)
			}
			if _, err := Load(); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}
