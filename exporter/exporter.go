package exporter

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"reflect"
	"strings"
	"sync"

	"github.com/prometheus/client_golang/prometheus"
	promcollectors "github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Exporter struct {
	cfg        Config
	registry   *prometheus.Registry
	collectors map[string]struct{}
	semaphore  chan struct{}
	mu         sync.Mutex
	serverMu   sync.Mutex
	server     *http.Server
}

func New(cfg Config) (*Exporter, error) {
	normalized, err := normalizeConfig(cfg)
	if err != nil {
		return nil, err
	}

	registry := prometheus.NewRegistry()
	if normalized.EnableGoMetrics {
		if err := registry.Register(promcollectors.NewGoCollector()); err != nil {
			return nil, fmt.Errorf("register Go runtime metrics: %w", err)
		}
	}
	if normalized.EnableProcessMetrics {
		if err := registry.Register(promcollectors.NewProcessCollector(promcollectors.ProcessCollectorOpts{})); err != nil {
			return nil, fmt.Errorf("register process metrics: %w", err)
		}
	}

	return &Exporter{
		cfg:        normalized,
		registry:   registry,
		collectors: make(map[string]struct{}),
		semaphore:  make(chan struct{}, normalized.MaxConcurrency),
	}, nil
}

func (e *Exporter) Register(collector Collector) error {
	if isNilCollector(collector) {
		return fmt.Errorf("collector must not be nil")
	}

	name := strings.TrimSpace(collector.Name())
	if name == "" {
		return fmt.Errorf("collector name must not be empty")
	}

	e.mu.Lock()
	defer e.mu.Unlock()

	if _, exists := e.collectors[name]; exists {
		return fmt.Errorf("collector %q already registered", name)
	}

	adapter := newCollectorAdapter(name, collector, e.cfg.CollectorTimeout, e.semaphore)
	if err := e.registry.Register(adapter); err != nil {
		return fmt.Errorf("register collector %q: %w", name, err)
	}

	e.collectors[name] = struct{}{}
	return nil
}

func isNilCollector(collector Collector) bool {
	if collector == nil {
		return true
	}
	value := reflect.ValueOf(collector)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Ptr, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}

func (e *Exporter) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle(e.cfg.MetricsPath, promhttp.HandlerFor(e.registry, promhttp.HandlerOpts{
		ErrorHandling: promhttp.ContinueOnError,
	}))
	mux.HandleFunc(e.cfg.HealthPath, func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = fmt.Fprintln(w, "ok")
	})
	return mux
}

func (e *Exporter) Start() error {
	e.serverMu.Lock()
	defer e.serverMu.Unlock()

	if e.server != nil {
		return fmt.Errorf("exporter server already started")
	}

	listener, err := net.Listen("tcp", e.cfg.Address)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", e.cfg.Address, err)
	}

	server := &http.Server{
		Addr:              e.cfg.Address,
		Handler:           e.Handler(),
		ReadHeaderTimeout: e.cfg.ReadHeaderTimeout,
		ReadTimeout:       e.cfg.ReadTimeout,
		WriteTimeout:      e.cfg.WriteTimeout,
		IdleTimeout:       e.cfg.IdleTimeout,
	}
	e.server = server

	go func() {
		err := server.Serve(listener)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("exporter server stopped unexpectedly: %v", err)
		}

		e.serverMu.Lock()
		if e.server == server {
			e.server = nil
		}
		e.serverMu.Unlock()
	}()

	return nil
}

func (e *Exporter) Shutdown(ctx context.Context) error {
	e.serverMu.Lock()
	server := e.server
	e.serverMu.Unlock()
	if server == nil {
		return nil
	}

	if err := server.Shutdown(ctx); err != nil {
		return fmt.Errorf("shutdown exporter server: %w", err)
	}

	e.serverMu.Lock()
	if e.server == server {
		e.server = nil
	}
	e.serverMu.Unlock()
	return nil
}
