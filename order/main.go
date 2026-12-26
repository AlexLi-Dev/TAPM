// Author: Lutong.li
package main

import (
	"net/http"

	skupb "github.com/AlexLi-Dev/TAPM/api/proto/gen/sku/v1"
	userpb "github.com/AlexLi-Dev/TAPM/api/proto/gen/user/v1"
	"github.com/AlexLi-Dev/order/api"
	"github.com/AlexLi-Dev/order/grpcclient"
	"github.com/AlexLi-Dev/tapm"
)

func main() {
	// 初始化db，websever，grpcclient
	tapm.Infra.Init(
		tapm.InfraDbOption("webook:123456@tcp(127.0.0.1:13306)/webook"),
		tapm.InfraEnableApm("http://127.0.0.1:9411/api/v2/spans"),
	)

	// 初始化skuclient
	connsku := tapm.NewGrpcClient(":8082")
	grpcclient.Skuclient = skupb.NewSkuServiceClient(connsku)
	connuser := tapm.NewGrpcClient(":8083")
	grpcclient.Userclient = userpb.NewUserServiceClient(connuser)

	// todo grpcclient init
	//httpserver := tapm.NewHttpServer(":8081")
	httpserver := tapm.NewHttpServerdef(":8081")
	httpserver.HandleFunc("/healthy", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("order service"))
	})
	httpserver.HandleFunc("/order/add", api.Orders.Add)
	tapm.Endpoint.Start()
}
