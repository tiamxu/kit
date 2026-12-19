package exporter

import (
	"context"

	"github.com/prometheus/client_golang/prometheus"
)

type Collector interface {
	Name() string
	Describe(chan<- *prometheus.Desc)
	Collect(context.Context) ([]prometheus.Metric, error)
}
