// Author: Lutong.li
package tapm

import (
	"regexp"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	io_prometheus_client "github.com/prometheus/client_model/go"
	"google.golang.org/protobuf/proto"
)

const (
	TypeHttp  = "http"
	TypeGrpc  = "grpc"
	TypeMysql = "mysql"
)

type customMetricsRegistry struct {
	*prometheus.Registry
	customLabels []*io_prometheus_client.LabelPair
}

func newCustomMetricsRegistry(Label map[string]string) *customMetricsRegistry {
	c := &customMetricsRegistry{
		Registry:     prometheus.NewRegistry(),
		customLabels: make([]*io_prometheus_client.LabelPair, 0),
	}
	for k, v := range Label {
		c.customLabels = append(c.customLabels, &io_prometheus_client.LabelPair{
			Name:  proto.String(k),
			Value: proto.String(v),
		})
	}
	return c
}

func (c *customMetricsRegistry) Gather() ([]*io_prometheus_client.MetricFamily, error) {
	metricFamilies, err := c.Registry.Gather()
	if err != nil {
		return nil, err
	}
	for _, mf := range metricFamilies {
		metrics := mf.Metric
		for _, metric := range metrics {
			metric.Label = append(metric.Label, c.customLabels...)
		}
	}
	return metricFamilies, err
}

// server
var (
	ServerHandleCounter = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "tapm",
		Subsystem: "tapm_http_server",
		Name:      "server_handle_total",
		Help:      "Number of server handle requests",
	}, []string{"type", "method"})

	ServerhandleSecondsHistogram = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "tapm",
		Subsystem: "tapm_http_server",
		Name:      "server_handle_seconds",
		Help:      "Number of server handle request seconds",
	}, []string{"type", "method", "status"})
)

// client
var (
	ClientHandleCounter = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "tapm",
		Subsystem: "tapm_http_client",
		Name:      "client_handle_total",
		Help:      "Number of server handle requests",
	}, []string{"type", "method", "server"})

	ClienthandleSecondsHistogram = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "tapm",
		Subsystem: "tapm_http_client",
		Name:      "client_handle_seconds",
		Help:      "Number of server handle request seconds",
	}, []string{"type", "method", "server"})
)

var (
	LibraryCounter = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "tapm",
		Subsystem: "tapm_mysql_lib",
		Name:      "lib_handle_total",
		Help:      "Number of lib handle requests",
	}, []string{"type", "method", "table_name", "server"})
)

var (
	MetricsRegistry = newCustomMetricsRegistry(map[string]string{
		"host": HostName(),
		"app":  AppName(),
	})
)

// 关于端与端之间的流量
var (
	ServerHandleCounterPeer = prometheus.NewCounterVec(prometheus.CounterOpts{
		Namespace: "tapm",
		Subsystem: "grpc",
		Name:      "server_handle_total_peer",
	}, []string{"type", "method", "peer", "peer_host"})

	ServerhandleSecondsHistogramPeer = prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Namespace: "tapm",
		Subsystem: "grpc",
		Name:      "server_handle_seconds_peer",
	}, []string{"type", "method", "status", "peer", "peer_host"})
)

func init() {
	MetricsRegistry.MustRegister(ServerHandleCounter, ServerhandleSecondsHistogram,
		ClienthandleSecondsHistogram, ClientHandleCounter, LibraryCounter, ServerHandleCounterPeer, ServerhandleSecondsHistogramPeer)

	MetricsRegistry.MustRegister(
		collectors.NewGoCollector(
			collectors.WithGoCollectorRuntimeMetrics(
				collectors.GoRuntimeMetricsRule{
					Matcher: regexp.MustCompile("/.*")}),
		),
		collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}),
	)
}
