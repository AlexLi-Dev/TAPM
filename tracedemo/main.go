package main

import (
	"context"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/exporters/zipkin"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/stdout/stdoutmetric"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.45.0"
	trace2 "go.opentelemetry.io/otel/trace"
)

func main() {
	res, err := newResource("test-demo", "v1.0.0")
	if err != nil {
		panic(err)
	}

	// 设置传播器。
	prop := newPropagator() // 传播器的作用就是让一个traceid 可以在很多服务中传递下去，窜起来
	otel.SetTextMapPropagator(prop)

	// 设置跟踪提供程序。
	tp, err := newTraceProvider(res)
	if err != nil {
		panic(err)
	}
	defer tp.Shutdown(context.Background())
	otel.SetTracerProvider(tp)

	server := gin.Default()
	server.GET("/test", func(ginctx *gin.Context) {
		// 获取一个人tracer，设置一个名字
		tracer := otel.Tracer("opentelemetry/main.go")
		var ctx context.Context = ginctx
		var span trace2.Span
		//ctx, span = tracer.Start(ctx, "top-span")
		ctx, span = tracer.Start(ctx, "top-span", trace2.WithSpanKind(trace2.SpanKindClient))
		defer span.End(trace2.WithStackTrace(true))
		span.AddEvent("event-1")
		span.SetName("查询测试链路")
		span.AddEvent("order.received", trace2.WithAttributes(
			attribute.String("order_id", "12345"),
		))
		// 事件 2：库存扣减
		rand.Seed(time.Now().UnixNano())

		span.AddEvent("inventory.deducted", trace2.WithAttributes(
			attribute.Int("quantity", rand.Int()),
		))

		// 事件 3：支付发起
		span.AddEvent("payment.initiated", trace2.WithAttributes(
			attribute.String("payment_method", "alipay"),
		))

		// 事件 4：支付完成
		span.AddEvent("payment.completed", trace2.WithAttributes(
			attribute.Float64("amount", 99.9),
		))

		time.Sleep(1 * time.Second)
		ctx, subspan := tracer.Start(ctx, "sub-span", trace2.WithSpanKind(trace2.SpanKindConsumer))
		/*
			OpenTelemetry 定义了五种 SpanKind，用来区分操作的性质：
			Internal（内部）：应用内部的操作，比如一个纯计算函数、一次内存中的数据处理。它是默认值，当你 tracer.Start 时没有显式指定 Kind，就会用这个。
			Server（服务端）：处理来自外部的入站请求（比如你的 Gin Handler 处理一个 HTTP 请求）。
			Client（客户端）：向外部服务发起出站请求（比如你调用下游的 RPC 或 HTTP 接口）。
			Producer / Consumer：与消息队列（如 Kafka）交互，发送或消费消息。


		*/
		defer subspan.End(trace2.WithTimestamp(time.Now()))
		//span.RecordError()  // 可以记录error

		time.Sleep(3 * time.Second)
		subspan.SetName("密码校验 ")
		subspan.SetAttributes(attribute.String("key1", "value2"))

		for i := 0; i < 10; i++ {
			_, subspan := tracer.Start(ctx, "sub-span"+strconv.FormatInt(int64(i), 10), trace2.WithSpanKind(trace2.SpanKindConsumer))
			<-time.After(1 * time.Second)
			subspan.End(trace2.WithTimestamp(time.Now()))
		}

		ginctx.String(http.StatusOK, "hello world")
		return
	})
	if err := server.Run(":8080"); err != nil {
		panic(err)
	}
	//trace2.ContextWithSpanContext() 这是用来放入trace 到 context中的
	//trace2.SpanFromContext(ginctx.Request.Context())  从上下文中取出span，保持连贯性
}

func newResource(serviceName, serviceVersion string) (*resource.Resource, error) {
	return resource.Merge(resource.Default(),
		resource.NewWithAttributes(semconv.SchemaURL,
			semconv.ServiceName(serviceName),
			semconv.ServiceVersion(serviceVersion),
		))
}

func newPropagator() propagation.TextMapPropagator {
	return propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{},
	)
}

func newTraceProvider(res *resource.Resource) (*trace.TracerProvider, error) {
	// Jaeger 兼容 Zipkin v2 格式，端点路径固定为 /api/v2/spans
	traceExporter, err := zipkin.New(
		"http://localhost:9411/api/v2/spans",
	)
	if err != nil {
		return nil, err
	}

	traceProvider := trace.NewTracerProvider(
		trace.WithBatcher(traceExporter,
			// 默认 5 秒，演示用设为 1 秒
			trace.WithBatchTimeout(time.Second)),
		trace.WithResource(res),
	)
	return traceProvider, nil
}

func newMeterProvider(res *resource.Resource) (*metric.MeterProvider, error) {
	metricExporter, err := stdoutmetric.New()
	if err != nil {
		return nil, err
	}

	meterProvider := metric.NewMeterProvider(
		metric.WithResource(res),
		metric.WithReader(metric.NewPeriodicReader(metricExporter,
			// 默认是1分钟，这里设置为3秒以演示目的。
			metric.WithInterval(3*time.Second))),
	)
	return meterProvider, nil
}
