package exporter

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type collectorAdapter struct {
	collector    Collector
	timeout      time.Duration
	semaphore    chan struct{}
	successDesc  *prometheus.Desc
	durationDesc *prometheus.Desc
	errorsDesc   *prometheus.Desc
	timeoutsDesc *prometheus.Desc
	errorsTotal  atomic.Uint64
	timeoutTotal atomic.Uint64
}

type collectResult struct {
	metrics []prometheus.Metric
	err     error
}

func newCollectorAdapter(name string, collector Collector, timeout time.Duration, semaphore chan struct{}) *collectorAdapter {
	labels := prometheus.Labels{"collector": name}
	return &collectorAdapter{
		collector:    collector,
		timeout:      timeout,
		semaphore:    semaphore,
		successDesc:  prometheus.NewDesc("exporter_collector_success", "Whether the last collector scrape succeeded.", nil, labels),
		durationDesc: prometheus.NewDesc("exporter_collector_duration_seconds", "Duration of the last collector scrape in seconds.", nil, labels),
		errorsDesc:   prometheus.NewDesc("exporter_collector_errors_total", "Total number of collector errors.", nil, labels),
		timeoutsDesc: prometheus.NewDesc("exporter_collector_timeouts_total", "Total number of collector timeouts.", nil, labels),
	}
}

func (a *collectorAdapter) Describe(ch chan<- *prometheus.Desc) {
	a.collector.Describe(ch)
	ch <- a.successDesc
	ch <- a.durationDesc
	ch <- a.errorsDesc
	ch <- a.timeoutsDesc
}

func (a *collectorAdapter) Collect(ch chan<- prometheus.Metric) {
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), a.timeout)
	defer cancel()

	select {
	case a.semaphore <- struct{}{}:
	case <-ctx.Done():
		a.timeoutTotal.Add(1)
		a.sendSelfMetrics(ch, false, time.Since(started))
		return
	}

	resultCh := make(chan collectResult, 1)
	go func() {
		result := collectResult{}
		defer func() {
			if recovered := recover(); recovered != nil {
				result.metrics = nil
				result.err = fmt.Errorf("collector panic: %v", recovered)
			}
			<-a.semaphore
			resultCh <- result
		}()

		result.metrics, result.err = a.collector.Collect(ctx)
	}()

	select {
	case result := <-resultCh:
		if result.err != nil {
			a.errorsTotal.Add(1)
			a.sendSelfMetrics(ch, false, time.Since(started))
			return
		}
		for _, metric := range result.metrics {
			ch <- metric
		}
		a.sendSelfMetrics(ch, true, time.Since(started))
	case <-ctx.Done():
		a.timeoutTotal.Add(1)
		a.sendSelfMetrics(ch, false, time.Since(started))
	}
}

func (a *collectorAdapter) sendSelfMetrics(ch chan<- prometheus.Metric, success bool, duration time.Duration) {
	successValue := 0.0
	if success {
		successValue = 1
	}

	ch <- prometheus.MustNewConstMetric(a.successDesc, prometheus.GaugeValue, successValue)
	ch <- prometheus.MustNewConstMetric(a.durationDesc, prometheus.GaugeValue, duration.Seconds())
	ch <- prometheus.MustNewConstMetric(a.errorsDesc, prometheus.CounterValue, float64(a.errorsTotal.Load()))
	ch <- prometheus.MustNewConstMetric(a.timeoutsDesc, prometheus.CounterValue, float64(a.timeoutTotal.Load()))
}
