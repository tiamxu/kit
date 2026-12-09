package exporter_test

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/tiamxu/kit/exporter"
)

type exampleCollector struct {
	desc *prometheus.Desc
}

func newExampleCollector() *exampleCollector {
	return &exampleCollector{
		desc: prometheus.NewDesc(
			"example_service_healthy_instances",
			"Current number of healthy service instances.",
			[]string{"service"},
			nil,
		),
	}
}

func (c *exampleCollector) Name() string {
	return "example"
}

func (c *exampleCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.desc
}

func (c *exampleCollector) Collect(context.Context) ([]prometheus.Metric, error) {
	return []prometheus.Metric{
		prometheus.MustNewConstMetric(c.desc, prometheus.GaugeValue, 2, "order-service"),
	}, nil
}

func Example() {
	exp, err := exporter.New(exporter.Config{Address: ":9108"})
	if err != nil {
		return
	}
	if err := exp.Register(newExampleCollector()); err != nil {
		return
	}

	_ = exp.Handler()
}
