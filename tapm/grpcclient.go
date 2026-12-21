// Author: Lutong.li
package tapm

import (
	"context"

	"google.golang.org/grpc"
)

type GrpcClient struct {
	*grpc.ClientConn
}

func newGrpcClient(addr string) *GrpcClient {
	conn, err := grpc.Dial(addr, grpc.WithUnaryInterceptor(UnaryInterceptor()), grpc.WithInsecure())
	if err != nil {
		panic(err)
	}
	return &GrpcClient{conn}
}

func UnaryInterceptor() grpc.UnaryClientInterceptor {
	return func(ctx context.Context, method string, req, reply any, cc *grpc.ClientConn, invoker grpc.UnaryInvoker, opts ...grpc.CallOption) error {
		err := invoker(ctx, method, req, reply, cc, opts...)
		return err
	}
}
