package exporter

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type testCollector struct {
	name string
	desc *prometheus.Desc
	fn   func(context.Context) ([]prometheus.Metric, error)
}

func (c *testCollector) Name() string {
	return c.name
}

func (c *testCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.desc
}

func (c *testCollector) Collect(ctx context.Context) ([]prometheus.Metric, error) {
	return c.fn(ctx)
}

func newGaugeCollector(name, metricName string, value float64) *testCollector {
	desc := prometheus.NewDesc(metricName, metricName, nil, nil)
	return &testCollector{
		name: name,
		desc: desc,
		fn: func(context.Context) ([]prometheus.Metric, error) {
			return []prometheus.Metric{
				prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, value),
			}, nil
		},
	}
}

func TestRegisterRejectsNilEmptyAndDuplicateCollectors(t *testing.T) {
	exp, err := New(Config{})
	if err != nil {
		t.Fatalf("new exporter: %v", err)
	}

	if err := exp.Register(nil); err == nil {
		t.Fatal("expected nil collector error")
	}
	var typedNil *testCollector
	if err := exp.Register(typedNil); err == nil {
		t.Fatal("expected typed nil collector error")
	}

	empty := newGaugeCollector("", "empty_metric", 1)
	if err := exp.Register(empty); err == nil {
		t.Fatal("expected empty collector name error")
	}

	collector := newGaugeCollector("demo", "demo_value", 1)
	if err := exp.Register(collector); err != nil {
		t.Fatalf("register collector: %v", err)
	}
	if err := exp.Register(collector); err == nil {
		t.Fatal("expected duplicate collector error")
	}
}

func TestNewRejectsInvalidConfig(t *testing.T) {
	if _, err := New(Config{MetricsPath: "metrics"}); err == nil {
		t.Fatal("expected invalid config error")
	}
}

func TestRegisterUsesNormalizedCollectorName(t *testing.T) {
	exp, err := New(Config{})
	if err != nil {
		t.Fatalf("new exporter: %v", err)
	}
	if err := exp.Register(newGaugeCollector(" demo ", "normalized_value", 1)); err != nil {
		t.Fatalf("register collector: %v", err)
	}

	metrics := scrapeMetrics(t, exp)
	if got := metricTextValue(t, metrics, "exporter_collector_success", "demo"); got != 1 {
		t.Fatalf("expected normalized collector label, got %v", got)
	}
}

func TestCollectSuccess(t *testing.T) {
	exp, err := New(Config{})
	if err != nil {
		t.Fatalf("new exporter: %v", err)
	}
	if err := exp.Register(newGaugeCollector("demo", "demo_value", 7)); err != nil {
		t.Fatalf("register collector: %v", err)
	}

	metrics := scrapeMetrics(t, exp)
	if got := metricTextValue(t, metrics, "demo_value", ""); got != 7 {
		t.Fatalf("expected demo value 7, got %v", got)
	}
	if got := metricTextValue(t, metrics, "exporter_collector_success", "demo"); got != 1 {
		t.Fatalf("expected collector success 1, got %v", got)
	}
	if got := metricTextValue(t, metrics, "exporter_collector_duration_seconds", "demo"); got < 0 {
		t.Fatalf("expected non-negative duration, got %v", got)
	}
	if got := metricTextValue(t, metrics, "exporter_collector_errors_total", "demo"); got != 0 {
		t.Fatalf("expected errors total 0, got %v", got)
	}
	if got := metricTextValue(t, metrics, "exporter_collector_timeouts_total", "demo"); got != 0 {
		t.Fatalf("expected timeouts total 0, got %v", got)
	}
}

func TestCollectError(t *testing.T) {
	desc := prometheus.NewDesc("error_value", "error value", nil, nil)
	collector := &testCollector{
		name: "error",
		desc: desc,
		fn: func(context.Context) ([]prometheus.Metric, error) {
			return []prometheus.Metric{
				prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, 1),
			}, errors.New("collect failed")
		},
	}
	exp, err := New(Config{})
	if err != nil {
		t.Fatalf("new exporter: %v", err)
	}
	if err := exp.Register(collector); err != nil {
		t.Fatalf("register collector: %v", err)
	}

	metrics := scrapeMetrics(t, exp)
	if metricTextExists(metrics, "error_value") {
		t.Fatal("failed collector must not expose business metrics")
	}
	if got := metricTextValue(t, metrics, "exporter_collector_success", "error"); got != 0 {
		t.Fatalf("expected collector success 0, got %v", got)
	}
	if got := metricTextValue(t, metrics, "exporter_collector_errors_total", "error"); got != 1 {
		t.Fatalf("expected errors total 1, got %v", got)
	}
}

func TestCollectPanic(t *testing.T) {
	desc := prometheus.NewDesc("panic_value", "panic value", nil, nil)
	collector := &testCollector{
		name: "panic",
		desc: desc,
		fn: func(context.Context) ([]prometheus.Metric, error) {
			panic("collect panic")
		},
	}
	exp, err := New(Config{})
	if err != nil {
		t.Fatalf("new exporter: %v", err)
	}
	if err := exp.Register(collector); err != nil {
		t.Fatalf("register collector: %v", err)
	}

	metrics := scrapeMetrics(t, exp)
	if metricTextExists(metrics, "panic_value") {
		t.Fatal("panicked collector must not expose business metrics")
	}
	if got := metricTextValue(t, metrics, "exporter_collector_success", "panic"); got != 0 {
		t.Fatalf("expected collector success 0, got %v", got)
	}
	if got := metricTextValue(t, metrics, "exporter_collector_errors_total", "panic"); got != 1 {
		t.Fatalf("expected errors total 1, got %v", got)
	}
}

func TestCollectTimeout(t *testing.T) {
	desc := prometheus.NewDesc("timeout_value", "timeout value", nil, nil)
	collector := &testCollector{
		name: "timeout",
		desc: desc,
		fn: func(context.Context) ([]prometheus.Metric, error) {
			time.Sleep(150 * time.Millisecond)
			return []prometheus.Metric{
				prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, 1),
			}, nil
		},
	}
	exp, err := New(Config{CollectorTimeout: 20 * time.Millisecond})
	if err != nil {
		t.Fatalf("new exporter: %v", err)
	}
	if err := exp.Register(collector); err != nil {
		t.Fatalf("register collector: %v", err)
	}

	started := time.Now()
	metrics := scrapeMetrics(t, exp)
	if elapsed := time.Since(started); elapsed >= 100*time.Millisecond {
		t.Fatalf("expected timeout before collector returned, took %s", elapsed)
	}
	if metricTextExists(metrics, "timeout_value") {
		t.Fatal("timed out collector must not expose business metrics")
	}
	if got := metricTextValue(t, metrics, "exporter_collector_success", "timeout"); got != 0 {
		t.Fatalf("expected collector success 0, got %v", got)
	}
	if got := metricTextValue(t, metrics, "exporter_collector_timeouts_total", "timeout"); got != 1 {
		t.Fatalf("expected timeouts total 1, got %v", got)
	}
}

func TestMaxConcurrency(t *testing.T) {
	const limit = int32(2)
	var active atomic.Int32
	var peak atomic.Int32
	started := make(chan struct{}, 4)
	release := make(chan struct{})

	exp, err := New(Config{
		CollectorTimeout: time.Second,
		MaxConcurrency:   int(limit),
	})
	if err != nil {
		t.Fatalf("new exporter: %v", err)
	}

	for i := 0; i < 4; i++ {
		name := fmt.Sprintf("collector_%d", i)
		desc := prometheus.NewDesc(fmt.Sprintf("concurrency_value_%d", i), "concurrency value", nil, nil)
		collector := &testCollector{
			name: name,
			desc: desc,
			fn: func(context.Context) ([]prometheus.Metric, error) {
				current := active.Add(1)
				defer active.Add(-1)
				for {
					observed := peak.Load()
					if current <= observed || peak.CompareAndSwap(observed, current) {
						break
					}
				}
				started <- struct{}{}
				<-release
				return []prometheus.Metric{
					prometheus.MustNewConstMetric(desc, prometheus.GaugeValue, 1),
				}, nil
			},
		}
		if err := exp.Register(collector); err != nil {
			t.Fatalf("register collector %s: %v", name, err)
		}
	}

	done := make(chan error, 1)
	go func() {
		_, gatherErr := exp.registry.Gather()
		done <- gatherErr
	}()

	for i := int32(0); i < limit; i++ {
		select {
		case <-started:
		case <-time.After(time.Second):
			t.Fatal("collectors did not start")
		}
	}
	select {
	case <-started:
		close(release)
		t.Fatalf("more than %d collectors started concurrently", limit)
	case <-time.After(50 * time.Millisecond):
	}

	close(release)
	if err := <-done; err != nil {
		t.Fatalf("gather metrics: %v", err)
	}
	if got := peak.Load(); got > limit {
		t.Fatalf("expected peak concurrency <= %d, got %d", limit, got)
	}
}

func TestHandlerRoutes(t *testing.T) {
	exp, err := New(Config{})
	if err != nil {
		t.Fatalf("new exporter: %v", err)
	}
	if err := exp.Register(newGaugeCollector("demo", "handler_value", 3)); err != nil {
		t.Fatalf("register collector: %v", err)
	}

	healthRecorder := httptest.NewRecorder()
	exp.Handler().ServeHTTP(healthRecorder, httptest.NewRequest(http.MethodGet, "/healthz", nil))
	if healthRecorder.Code != http.StatusOK {
		t.Fatalf("expected health status 200, got %d", healthRecorder.Code)
	}
	if healthRecorder.Body.String() != "ok\n" {
		t.Fatalf("expected health body ok, got %q", healthRecorder.Body.String())
	}

	metricsRecorder := httptest.NewRecorder()
	exp.Handler().ServeHTTP(metricsRecorder, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if metricsRecorder.Code != http.StatusOK {
		t.Fatalf("expected metrics status 200, got %d", metricsRecorder.Code)
	}
	if body := metricsRecorder.Body.String(); !strings.Contains(body, "handler_value 3") {
		t.Fatalf("expected handler metric, got %q", body)
	}
}

func TestHandlerCustomPaths(t *testing.T) {
	exp, err := New(Config{MetricsPath: "/custom-metrics", HealthPath: "/live"})
	if err != nil {
		t.Fatalf("new exporter: %v", err)
	}

	for _, path := range []string{"/custom-metrics", "/live"} {
		recorder := httptest.NewRecorder()
		exp.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusOK {
			t.Fatalf("expected %s status 200, got %d", path, recorder.Code)
		}
	}

	for _, path := range []string{"/metrics", "/healthz"} {
		recorder := httptest.NewRecorder()
		exp.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, path, nil))
		if recorder.Code != http.StatusNotFound {
			t.Fatalf("expected %s status 404, got %d", path, recorder.Code)
		}
	}
}

func TestStartRejectsSecondStartAndShutdown(t *testing.T) {
	exp, err := New(Config{Address: "127.0.0.1:0"})
	if err != nil {
		t.Fatalf("new exporter: %v", err)
	}
	if err := exp.Start(); err != nil {
		t.Fatalf("start exporter: %v", err)
	}
	if err := exp.Start(); err == nil {
		t.Fatal("expected second start to fail")
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if err := exp.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown exporter: %v", err)
	}
}

func TestShutdownBeforeStart(t *testing.T) {
	exp, err := New(Config{})
	if err != nil {
		t.Fatalf("new exporter: %v", err)
	}
	if err := exp.Shutdown(context.Background()); err != nil {
		t.Fatalf("shutdown exporter before start: %v", err)
	}
}

func TestRuntimeMetricsOptions(t *testing.T) {
	tests := []struct {
		name        string
		cfg         Config
		wantGo      bool
		wantProcess bool
	}{
		{name: "disabled by default", cfg: Config{}},
		{name: "go metrics", cfg: Config{EnableGoMetrics: true}, wantGo: true},
		{name: "process metrics", cfg: Config{EnableProcessMetrics: true}, wantProcess: true},
		{name: "all runtime metrics", cfg: Config{EnableGoMetrics: true, EnableProcessMetrics: true}, wantGo: true, wantProcess: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			exp, err := New(tt.cfg)
			if err != nil {
				t.Fatalf("new exporter: %v", err)
			}
			metrics := scrapeMetrics(t, exp)
			if got := metricTextHasPrefix(metrics, "go_"); got != tt.wantGo {
				t.Fatalf("expected go metrics %v, got %v", tt.wantGo, got)
			}
			if got := metricTextHasPrefix(metrics, "process_"); got != tt.wantProcess {
				t.Fatalf("expected process metrics %v, got %v", tt.wantProcess, got)
			}
		})
	}
}

func scrapeMetrics(t *testing.T, exp *Exporter) string {
	t.Helper()
	recorder := httptest.NewRecorder()
	exp.Handler().ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, exp.cfg.MetricsPath, nil))
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected metrics status 200, got %d: %s", recorder.Code, recorder.Body.String())
	}
	return recorder.Body.String()
}

func metricTextValue(t *testing.T, text, name, collector string) float64 {
	t.Helper()
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || !metricTextMatches(fields[0], name, collector) {
			continue
		}
		value, err := strconv.ParseFloat(fields[1], 64)
		if err != nil {
			t.Fatalf("parse metric %s value %q: %v", name, fields[1], err)
		}
		return value
	}
	t.Fatalf("metric %s for collector %s not found", name, collector)
	return 0
}

func metricTextMatches(identifier, name, collector string) bool {
	if collector == "" {
		return identifier == name || strings.HasPrefix(identifier, name+"{")
	}
	return strings.HasPrefix(identifier, name+"{") && strings.Contains(identifier, `collector="`+collector+`"`)
}

func metricTextExists(text, name string) bool {
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		line := scanner.Text()
		if strings.HasPrefix(line, name+" ") || strings.HasPrefix(line, name+"{") {
			return true
		}
	}
	return false
}

func metricTextHasPrefix(text, prefix string) bool {
	scanner := bufio.NewScanner(strings.NewReader(text))
	for scanner.Scan() {
		line := scanner.Text()
		if !strings.HasPrefix(line, "#") && strings.HasPrefix(line, prefix) {
			return true
		}
	}
	return false
}
