// Author: Lutong.li
package tapm

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutmetric"
	"go.opentelemetry.io/otel/exporters/zipkin"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	trace2 "go.opentelemetry.io/otel/trace"
)

const defaultSampleRatio = 1

// otelClient 封装 OpenTelemetry SDK 的生命周期
type otelClient struct {
	tpShutdown func(context.Context) error
	mpShutdown func(context.Context) error
	tracer     trace2.Tracer
}

func (o *otelClient) Tracer() trace2.Tracer {
	return o.tracer
}

var Otel = &otelClient{}

// Init 初始化 OTel SDK，服务名/版本/主机名自动获取
// endpoint 为 Zipkin 端点，必须是完整 URL
func (o *otelClient) Init(endpoint string) {
	serviceName := AppName()
	serviceVersion := buildVersion()
	hostname, _ := os.Hostname()

	res, err := newResource(serviceName, serviceVersion, hostname)
	if err != nil {
		panic(err)
	}

	otel.SetTextMapPropagator(newPropagator())

	tp, err := newTraceProvider(res, endpoint)
	if err != nil {
		panic(err)
	}
	otel.SetTracerProvider(tp)
	o.tpShutdown = tp.Shutdown

	mp, err := newMeterProvider(context.Background(), res)
	if err != nil {
		panic(err)
	}
	otel.SetMeterProvider(mp)
	o.mpShutdown = mp.Shutdown
	o.tracer = otel.Tracer(serviceName)
	globalCloser = append(globalCloser, Otel)
}

// Shutdown 清理 OTel 资源
func (o *otelClient) Shutdown(ctx context.Context) error {
	var err error
	if o.tpShutdown != nil {
		err = errors.Join(err, o.tpShutdown(ctx))
		o.tpShutdown = nil
	}
	if o.mpShutdown != nil {
		err = errors.Join(err, o.mpShutdown(ctx))
		o.mpShutdown = nil
	}
	return err
}

// Close 实现 closer 接口，内部用带超时的 Shutdown
func (o *otelClient) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := o.Shutdown(ctx); err != nil {
		_, _ = os.Stderr.WriteString("otel shutdown error: " + err.Error() + "\n")
	}
}

// appName 从可执行文件名取服务名
func AppName() string {
	if name := os.Getenv("OTEL_SERVICE_NAME"); name != "" {
		return name
	}
	// 跳过所有 -test. 开头的 flag 及其值
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		if strings.HasPrefix(arg, "-test.") {
			// 如果这个 flag 后面跟了值（没有 =），跳过值
			if !strings.Contains(arg, "=") && i+1 < len(os.Args) && !strings.HasPrefix(os.Args[i+1], "-") {
				i++
			}
			continue
		}
		if !strings.HasPrefix(arg, "-") {
			return arg
		}
	}
	// 兜底：可执行文件名
	if len(os.Args) > 0 && os.Args[0] != "" {
		base := filepath.Base(os.Args[0])
		if base != "" && base != "." && base != "/" &&
			!strings.HasPrefix(base, "go-build") &&
			!strings.HasPrefix(base, "___go_build_") &&
			!strings.HasSuffix(base, ".test") {
			return base
		}
	}
	return "unknown-service"
}

func HostName() string {
	hostname, _ := os.Hostname()
	return hostname
}

// buildVersion 从 Go 模块构建信息读版本
func buildVersion() string {
	if info, ok := debug.ReadBuildInfo(); ok &&
		info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	return "dev"
}

func newResource(serviceName, serviceVersion, hostname string) (*resource.Resource, error) {
	return resource.New(context.Background(),
		resource.WithAttributes(
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion(serviceVersion),
			semconv.HostName(hostname),
		),
	)
}

func newPropagator() propagation.TextMapPropagator {
	return propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
}

func newTraceProvider(res *resource.Resource, endpoint string) (*trace.TracerProvider, error) {
	var traceExporter trace.SpanExporter
	var err error

	if strings.HasPrefix(endpoint, "http://") || strings.HasPrefix(endpoint, "https://") {
		// Zipkin HTTP endpoint
		traceExporter, err = zipkin.New(endpoint)
	} else {
		// OTLP gRPC endpoint (host:port)
		traceExporter, err = otlptracegrpc.New(context.Background(),
			otlptracegrpc.WithEndpoint(endpoint),
			otlptracegrpc.WithInsecure(),
		)
	}
	if err != nil {
		return nil, err
	}

	return trace.NewTracerProvider(
		trace.WithBatcher(traceExporter, trace.WithBatchTimeout(time.Second)),
		trace.WithResource(res),
		trace.WithSampler(trace.ParentBased(trace.TraceIDRatioBased(defaultSampleRatio))),
	), nil
}

func newMeterProvider(ctx context.Context, res *resource.Resource) (*metric.MeterProvider, error) {
	metricExporter, err := stdoutmetric.New()
	if err != nil {
		return nil, err
	}
	return metric.NewMeterProvider(
		metric.WithResource(res),
		metric.WithReader(metric.NewPeriodicReader(metricExporter,
			metric.WithInterval(3*time.Second))),
	), nil
}

/*
otelClient.Init(endpoint)
  ├─ newResource(...)        → res（服务标识）
  ├─ newPropagator()         → otel.SetTextMapPropagator（跨进程传播）
  ├─ newTraceProvider(res)   → tp（追踪管道）→ otel.SetTracerProvider
  └─ newMeterProvider(res)   → mp（指标管道）→ otel.SetMeterProvider
*/
