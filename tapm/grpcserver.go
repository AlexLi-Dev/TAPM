// Author: Lutong.li
package tapm

import (
	"context"
	"net"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

type grpcServer struct {
	*grpc.Server
	addr string
}

func NewGrpcServer(addr string) *grpcServer {
	gsvc := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
		grpc.UnaryInterceptor(UnaryServerInterceptor()),
	)
	gserver := &grpcServer{gsvc, addr}
	globalStart = append(globalStart, gserver)
	globalCloser = append(globalCloser, gserver)
	return gserver
}

func (s *grpcServer) Start() {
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

func (s *grpcServer) Close() {
	s.Server.GracefulStop()
}

func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// todo 添加拦截器逻辑
		return handler(ctx, req)
	}
}
