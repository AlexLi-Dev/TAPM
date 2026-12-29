// Author: Lutong.li
package tapm

import (
	"context"
	"net/http"
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type server struct {
	mux *http.ServeMux
	*http.Server
}

func NewHttpServer(addr string) *server {
	mux := http.NewServeMux()
	// 用 otelhttp 包住整个 mux，自动为每个请求创建 Server Span
	handler := otelhttp.NewHandler(mux, "http-server",
		otelhttp.WithSpanNameFormatter(func(_ string, r *http.Request) string {
			return r.Method + " " + r.URL.Path
		}),
	)
	serve := &http.Server{Addr: addr, Handler: handler}
	httpserver := &server{mux, serve}
	globalStart = append(globalStart, httpserver)
	globalCloser = append(globalCloser, httpserver)
	return httpserver
}

func (h *server) Handle(pattern string, handler http.Handler) {
	h.mux.Handle(pattern, handler)
}

func (h *server) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	h.mux.HandleFunc(pattern, handler)
}

func (h *server) Start() {
	go func() {
		err := h.ListenAndServe()
		if err != nil {
			panic(err)
		}
	}()
}

func (h *server) Close() {
	err := h.Shutdown(context.Background())
	if err != nil {
		panic(err)
	}
}

const (
	HttpTracerName = "github.com/TAPM/tapm/http"
)

type serverdef struct {
	mux *http.ServeMux
	*http.Server
	tracer trace.Tracer
}

func NewHttpServerdef(addr string) *serverdef {
	mux := http.NewServeMux()
	// 用 otelhttp 包住整个 mux，自动为每个请求创建 Server Span
	serve := &http.Server{Addr: addr, Handler: mux}
	httpTracer := otel.Tracer(HttpTracerName)
	httpserver := &serverdef{mux: mux, Server: serve}
	httpserver.Handle("/metrics", promhttp.HandlerFor(MetricsRegistry, promhttp.HandlerOpts{
		Registry: MetricsRegistry,
	}))
	httpserver.tracer = httpTracer
	globalStart = append(globalStart, httpserver)
	globalCloser = append(globalCloser, httpserver)
	return httpserver
}

func (h *serverdef) Handle(pattern string, handler http.Handler) {
	h.mux.Handle(pattern, &tracerHandler{
		handler,
		h.tracer,
	})
}

func (h *serverdef) HandleFunc(pattern string, handler func(http.ResponseWriter, *http.Request)) {
	h.Handle(pattern, http.HandlerFunc(handler))
}

func (h *serverdef) Start() {
	go func() {
		err := h.ListenAndServe()
		if err != nil {
			panic(err)
		}
	}()
}

func (h *serverdef) Close() {
	err := h.Shutdown(context.Background())
	if err != nil {
		panic(err)
	}
}

type tracerHandler struct {
	handler http.Handler
	htracer trace.Tracer
}

type respWriteWrapper struct {
	http.ResponseWriter
	status int
}

func (r *respWriteWrapper) WriteHeader(statusCode int) {
	r.status = statusCode
	r.ResponseWriter.WriteHeader(statusCode)
}

func (t *tracerHandler) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	if t.htracer == nil {
		t.handler.ServeHTTP(writer, request)
		return
	}
	ctx := request.Context()
	ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(request.Header))
	ctx, span := t.htracer.Start(ctx, request.Method+" "+request.URL.Path)
	defer span.End()
	request = request.Clone(ctx)
	start := time.Now()
	ServerHandleCounterPeer.WithLabelValues(TypeHttp, request.Method+"."+request.URL.Path, "", "").Inc()
	ServerHandleCounter.WithLabelValues(TypeHttp, request.Method+"."+request.URL.Path).Inc()
	respwrapper := &respWriteWrapper{ResponseWriter: writer}
	t.handler.ServeHTTP(respwrapper, request)
	if respwrapper.status == 0 {
		respwrapper.status = http.StatusOK
	}
	cost := time.Since(start)
	ServerhandleSecondsHistogram.WithLabelValues(TypeHttp, request.Method+"."+request.URL.Path, strconv.Itoa(respwrapper.status)).Observe(float64(cost / time.Second))
	ServerhandleSecondsHistogramPeer.WithLabelValues(TypeHttp, request.Method+"."+request.URL.Path, strconv.Itoa(respwrapper.status), " ", " ").Observe(float64(cost / time.Second))
	span.SetAttributes(
		attribute.Int("http.status_code", respwrapper.status),
		attribute.Float64("http.duration", cost.Seconds()),
	)

	return
}
