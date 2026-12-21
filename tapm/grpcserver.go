// Author: Lutong.li
package tapm

import (
	"context"
	"net"

	"google.golang.org/grpc"
)

type grpcServer struct {
	*grpc.Server
	addr string
}

func NewGrpcServer(addr string) *grpcServer {
	gsvc := grpc.NewServer(grpc.UnaryInterceptor(UnaryServerInterceptor()))
	return &grpcServer{gsvc, addr}
}

func (s *grpcServer) Start() {
	l, err := net.Listen("tcp", s.addr)
	if err != nil {
		panic(err)
	}
	go func() {
		err := s.Serve(l)
		if err != nil {
			panic(err)
		}
	}()

}

func UnaryServerInterceptor() grpc.UnaryServerInterceptor {
	return func(ctx context.Context, req interface{}, info *grpc.UnaryServerInfo, handler grpc.UnaryHandler) (interface{}, error) {
		// todo 添加拦截器逻辑
		return handler(ctx, req)
	}
}
