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
		tapm.InfraEnableApm("http://127.0.0.1:9411/api/v2/spans"))

	// todo grpcclient init
	grpcserver := tapm.NewGrpcServer(":8083")
	userpb.RegisterUserServiceServer(grpcserver, grpc.NewUserService())

	tapm.Endpoint.Start()
}
