package exporter

import (
	"testing"
	"time"
)

func TestNormalizeConfigAppliesDefaults(t *testing.T) {
	cfg, err := normalizeConfig(Config{})
	if err != nil {
		t.Fatalf("normalize config: %v", err)
	}

	if cfg.Address != ":9108" {
		t.Fatalf("expected default address :9108, got %q", cfg.Address)
	}
	if cfg.MetricsPath != "/metrics" {
		t.Fatalf("expected default metrics path /metrics, got %q", cfg.MetricsPath)
	}
	if cfg.HealthPath != "/healthz" {
		t.Fatalf("expected default health path /healthz, got %q", cfg.HealthPath)
	}
	if cfg.CollectorTimeout != 10*time.Second {
		t.Fatalf("expected default collector timeout 10s, got %s", cfg.CollectorTimeout)
	}
	if cfg.MaxConcurrency != 4 {
		t.Fatalf("expected default max concurrency 4, got %d", cfg.MaxConcurrency)
	}
	if cfg.ReadHeaderTimeout != 5*time.Second {
		t.Fatalf("expected default read header timeout 5s, got %s", cfg.ReadHeaderTimeout)
	}
	if cfg.ReadTimeout != 15*time.Second {
		t.Fatalf("expected default read timeout 15s, got %s", cfg.ReadTimeout)
	}
	if cfg.WriteTimeout != 15*time.Second {
		t.Fatalf("expected default write timeout 15s, got %s", cfg.WriteTimeout)
	}
	if cfg.IdleTimeout != 60*time.Second {
		t.Fatalf("expected default idle timeout 60s, got %s", cfg.IdleTimeout)
	}
}

func TestNormalizeConfigPreservesExplicitValues(t *testing.T) {
	want := Config{
		Address:              "127.0.0.1:9200",
		MetricsPath:          "/custom-metrics",
		HealthPath:           "/live",
		CollectorTimeout:     3 * time.Second,
		MaxConcurrency:       2,
		ReadHeaderTimeout:    time.Second,
		ReadTimeout:          4 * time.Second,
		WriteTimeout:         5 * time.Second,
		IdleTimeout:          6 * time.Second,
		EnableGoMetrics:      true,
		EnableProcessMetrics: true,
	}

	got, err := normalizeConfig(want)
	if err != nil {
		t.Fatalf("normalize config: %v", err)
	}
	if got != want {
		t.Fatalf("expected %+v, got %+v", want, got)
	}
}

func TestNormalizeConfigRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
	}{
		{name: "metrics path", cfg: Config{MetricsPath: "metrics"}},
		{name: "health path", cfg: Config{HealthPath: "healthz"}},
		{name: "same paths", cfg: Config{MetricsPath: "/same", HealthPath: "/same"}},
		{name: "collector timeout", cfg: Config{CollectorTimeout: -time.Second}},
		{name: "max concurrency", cfg: Config{MaxConcurrency: -1}},
		{name: "read header timeout", cfg: Config{ReadHeaderTimeout: -time.Second}},
		{name: "read timeout", cfg: Config{ReadTimeout: -time.Second}},
		{name: "write timeout", cfg: Config{WriteTimeout: -time.Second}},
		{name: "idle timeout", cfg: Config{IdleTimeout: -time.Second}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := normalizeConfig(tt.cfg); err == nil {
				t.Fatalf("expected error for %+v", tt.cfg)
			}
		})
	}
}

func TestNormalizeConfigRejectsInvalidHTTPPaths(t *testing.T) {
	tests := []struct {
		name string
		path string
	}{
		{name: "wildcard", path: "/metrics/{value}"},
		{name: "query", path: "/metrics?format=text"},
		{name: "fragment", path: "/metrics#section"},
		{name: "whitespace", path: "/metrics path"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := normalizeConfig(Config{MetricsPath: tt.path}); err == nil {
				t.Fatalf("expected error for metrics path %q", tt.path)
			}
		})
	}
}
