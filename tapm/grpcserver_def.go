// Author: Lutong.li
package tapm

import (
	"context"
	"net"
	"strconv"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	grpcServerTracerName = "github.com/TAPM/tapm/grpc_server_def"
)

type grpcServerdef struct {
	*grpc.Server
	addr string
}

func NewGrpcServerdef(addr string) *grpcServerdef {
	gsvc := grpc.NewServer(
		grpc.UnaryInterceptor(UnaryServerInterceptordef()),
	)
	gserver := &grpcServerdef{gsvc, addr}
	globalStart = append(globalStart, gserver)
	globalCloser = append(globalCloser, gserver)
	return gserver
}

func (s *grpcServerdef) Start() {
	l, err := net.Listen("tcp", s.addr)
	if err != nil {
		panic(err)
	}
	go func() {
		if err := s.Serve(l); err != nil {
			panic(err)
		}
	}()
}

func (s *grpcServerdef) Close() {
	s.Server.GracefulStop()
}

func UnaryServerInterceptordef() grpc.UnaryServerInterceptor {
	grpcserverTracer := otel.Tracer(grpcServerTracerName)
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		md, ok := metadata.FromIncomingContext(ctx)
		if !ok {
			md = metadata.MD{}
		}
		ctx = otel.GetTextMapPropagator().Extract(ctx, &metadataSupplier{metadata: &md})
		ctx, span := grpcserverTracer.Start(ctx, info.FullMethod, trace.WithSpanKind(trace.SpanKindServer))
		start := time.Now()
		statusCode := codes.OK
		inputpeerapp := md.Get(peerApp)[0]
		inputpeerhost := md.Get(peerHost)[0]
		defer func() {
			span.SetAttributes(attribute.Float64("grpc.duration", time.Since(start).Seconds()))
			span.End()
			ServerhandleSecondsHistogramPeer.WithLabelValues(TypeGrpc, info.FullMethod, strconv.Itoa(int(statusCode)), inputpeerapp, inputpeerhost).Observe(time.Since(start).Seconds())
			ServerhandleSecondsHistogram.WithLabelValues(TypeGrpc, info.FullMethod, strconv.Itoa(int(statusCode))).Observe(time.Since(start).Seconds())
		}()
		ServerHandleCounterPeer.WithLabelValues(TypeGrpc, info.FullMethod, inputpeerapp, inputpeerhost).Inc()
		ServerHandleCounter.WithLabelValues(TypeGrpc, info.FullMethod).Inc()
		resp, err := handler(ctx, req)
		if err != nil {
			s, _ := status.FromError(err)
			statusCode = s.Code()
			span.RecordError(err, trace.WithTimestamp(time.Now()), trace.WithStackTrace(true))
			span.SetAttributes(attribute.Bool("error", true))
			span.SetAttributes(attribute.String("grpc.status_code", s.Code().String()))
		} else {
			span.SetAttributes(attribute.String("grpc.status_code", "OK"))
		}
		return resp, err
	}
}
