// Author: Lutong.li
package main

import (
	sku "github.com/AlexLi-Dev/TAPM/api/proto/gen/sku/v1"
	"github.com/AlexLi-Dev/sku/grpc"
	"github.com/AlexLi-Dev/tapm"
)

func main() {
	// 初始化db，websever，grpcclient
	tapm.Infra.Init(tapm.InfraDbOption("webook:123456@tcp(127.0.0.1:13306)/webook"),
		tapm.InfraEnableApm("127.0.0.1:54317"))

	// todo grpcclient init
	grpcserver := tapm.NewGrpcServerdef("127.0.0.1:8082")
	sku.RegisterSkuServiceServer(grpcserver, grpc.NewSkuServer())
	tapm.NewHttpServerdef("127.0.0.1:9082")
	tapm.Endpoint.Start()
}
