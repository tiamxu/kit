package exporter

import (
	"fmt"
	"strings"
	"time"
)

const (
	defaultAddress           = ":9108"
	defaultMetricsPath       = "/metrics"
	defaultHealthPath        = "/healthz"
	defaultCollectorTimeout  = 10 * time.Second
	defaultMaxConcurrency    = 4
	defaultReadHeaderTimeout = 5 * time.Second
	defaultReadTimeout       = 15 * time.Second
	defaultWriteTimeout      = 15 * time.Second
	defaultIdleTimeout       = 60 * time.Second
)

type Config struct {
	Address              string
	MetricsPath          string
	HealthPath           string
	CollectorTimeout     time.Duration
	MaxConcurrency       int
	ReadHeaderTimeout    time.Duration
	ReadTimeout          time.Duration
	WriteTimeout         time.Duration
	IdleTimeout          time.Duration
	EnableGoMetrics      bool
	EnableProcessMetrics bool
}

func DefaultConfig() Config {
	return Config{
		Address:           defaultAddress,
		MetricsPath:       defaultMetricsPath,
		HealthPath:        defaultHealthPath,
		CollectorTimeout:  defaultCollectorTimeout,
		MaxConcurrency:    defaultMaxConcurrency,
		ReadHeaderTimeout: defaultReadHeaderTimeout,
		ReadTimeout:       defaultReadTimeout,
		WriteTimeout:      defaultWriteTimeout,
		IdleTimeout:       defaultIdleTimeout,
	}
}

func normalizeConfig(cfg Config) (Config, error) {
	if cfg.CollectorTimeout < 0 {
		return Config{}, fmt.Errorf("collector timeout must not be negative")
	}
	if cfg.MaxConcurrency < 0 {
		return Config{}, fmt.Errorf("max concurrency must not be negative")
	}
	if cfg.ReadHeaderTimeout < 0 {
		return Config{}, fmt.Errorf("read header timeout must not be negative")
	}
	if cfg.ReadTimeout < 0 {
		return Config{}, fmt.Errorf("read timeout must not be negative")
	}
	if cfg.WriteTimeout < 0 {
		return Config{}, fmt.Errorf("write timeout must not be negative")
	}
	if cfg.IdleTimeout < 0 {
		return Config{}, fmt.Errorf("idle timeout must not be negative")
	}

	defaults := DefaultConfig()
	if cfg.Address == "" {
		cfg.Address = defaults.Address
	}
	if cfg.MetricsPath == "" {
		cfg.MetricsPath = defaults.MetricsPath
	}
	if cfg.HealthPath == "" {
		cfg.HealthPath = defaults.HealthPath
	}
	if cfg.CollectorTimeout == 0 {
		cfg.CollectorTimeout = defaults.CollectorTimeout
	}
	if cfg.MaxConcurrency == 0 {
		cfg.MaxConcurrency = defaults.MaxConcurrency
	}
	if cfg.ReadHeaderTimeout == 0 {
		cfg.ReadHeaderTimeout = defaults.ReadHeaderTimeout
	}
	if cfg.ReadTimeout == 0 {
		cfg.ReadTimeout = defaults.ReadTimeout
	}
	if cfg.WriteTimeout == 0 {
		cfg.WriteTimeout = defaults.WriteTimeout
	}
	if cfg.IdleTimeout == 0 {
		cfg.IdleTimeout = defaults.IdleTimeout
	}

	if err := validateHTTPPath("metrics", cfg.MetricsPath); err != nil {
		return Config{}, err
	}
	if err := validateHTTPPath("health", cfg.HealthPath); err != nil {
		return Config{}, err
	}
	if cfg.MetricsPath == cfg.HealthPath {
		return Config{}, fmt.Errorf("metrics path and health path must be different")
	}

	return cfg, nil
}

func validateHTTPPath(name, value string) error {
	if !strings.HasPrefix(value, "/") {
		return fmt.Errorf("%s path must start with /", name)
	}
	if strings.ContainsAny(value, " \t\r\n?#{}") {
		return fmt.Errorf("%s path must be a fixed URL path", name)
	}
	return nil
}
