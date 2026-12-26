// Author: Lutong.li
package tapm

import (
	"context"
	"net/http"
	"testing"
	"time"

	tapmv1 "github.com/AlexLi-Dev/TAPM/api/proto/gen/tapm/v1"
	config "github.com/AlexLi-Dev/tapm/conf"
)

func Test_infra_Init(t *testing.T) {
	Infra.Init(InfraDbOption(config.Config.DB.DSN1), InfraDbOption(config.Config.DB.DSN1))
}

func Test_NewHttpServer(t *testing.T) {
	s := NewHttpServer(":8080")
	s.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("Hello World"))
	})
	s.Start()
	time.Sleep(10 * time.Second)
}

type hellosvc struct {
	tapmv1.UnimplementedHelloServiceServer
}

func (svc *hellosvc) Receive(ctx context.Context, msg *tapmv1.HelloMsg) (*tapmv1.HelloMsg, error) {
	return msg, nil
}

func TestGrpc(t *testing.T) {
	go func() {
		s := NewGrpcServer(":8080")
		tapmv1.RegisterHelloServiceServer(s, &hellosvc{})
		s.Start()
	}()
	cl := NewGrpcClient("127.0.0.1:8080")
	gclient := tapmv1.NewHelloServiceClient(cl)
	resp, err := gclient.Receive(context.Background(), &tapmv1.HelloMsg{
		Msg: "Hello World service,i'm client",
	})
	if err != nil {
		t.Fatal(err)
	}
	t.Log(resp)
}
