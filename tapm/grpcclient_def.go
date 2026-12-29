// Author: Lutong.li
package tapm

import (
	"context"
	"time"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

const (
	grpcClietTracerName = "github.com/TAPM/tapm/grpc_client_def"
)

const (
	peerApp  = "peerApp"
	peerHost = "peerHost"
)

type GrpcClientdef struct {
	*grpc.ClientConn
}

func NewGrpcClientdef(addr, server string) *GrpcClientdef {
	conn, err := grpc.NewClient(addr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		grpc.WithUnaryInterceptor(UnaryInterceptordef(server)),
	)
	if err != nil {
		panic(err)
	}
	return &GrpcClientdef{conn}
}

func UnaryInterceptordef(server string) grpc.UnaryClientInterceptor {
	grpcclienttracer := otel.Tracer(grpcClietTracerName)
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		ctx, span := grpcclienttracer.Start(ctx, method, trace.WithSpanKind(trace.SpanKindClient))
		start := time.Now()
		defer func() {
			span.SetAttributes(attribute.Float64("grpc.request.time", time.Since(start).Seconds()))
			span.End()
			ClienthandleSecondsHistogram.WithLabelValues(TypeGrpc, method, server).Observe(time.Since(start).Seconds())
		}()
		md, ok := metadata.FromOutgoingContext(ctx)
		if !ok {
			md = metadata.MD{}
		}
		md.Set(peerApp, AppName())
		md.Set(peerHost, HostName())
		otel.GetTextMapPropagator().Inject(ctx, &metadataSupplier{&md})
		ctx = metadata.NewOutgoingContext(ctx, md)

		ClientHandleCounter.WithLabelValues(TypeGrpc, method, server).Inc()

		err := invoker(ctx, method, req, reply, cc, opts...)
		if err != nil {
			s, _ := status.FromError(err)
			span.RecordError(err, trace.WithTimestamp(time.Now()), trace.WithStackTrace(true))
			span.SetAttributes(attribute.Bool("error", true))
			span.SetAttributes(attribute.String("grpc.status_code", s.Code().String()))
		}
		return err
	}
}
