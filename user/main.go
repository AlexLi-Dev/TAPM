// Author: Lutong.li
package main

import (
	userpb "github.com/AlexLi-Dev/TAPM/api/proto/gen/user/v1"
	"github.com/AlexLi-Dev/tapm"
	"github.com/AlexLi-Dev/user/grpc"
)

func main() {
	// 初始化db，websever，grpcclient
	tapm.Infra.Init(tapm.InfraDbOption("webook:123456@tcp(127.0.0.1:13306)/webook"),
		tapm.InfraRedisOption("127.0.0.1:16379"),
		tapm.InfraEnableApm("127.0.0.1:54317"))

	// todo grpcclient init
	grpcserver := tapm.NewGrpcServerdef("127.0.0.1:8083")
	userpb.RegisterUserServiceServer(grpcserver, grpc.NewUserService())
	tapm.NewHttpServerdef("127.0.0.1:9083")
	tapm.Endpoint.Start()
}
