// Author: Lutong.li
package tapm

import (
	"context"
	"testing"
)

func TestRedisHook(t *testing.T) {
	Infra.Init(InfraRedisOption("127.0.0.1:16379"),
		InfraEnableApm("127.0.0.1:54317"),
	)
	_, _ = Infra.Rdb.Get(context.TODO(), "haha").Result()
	Endpoint.Close()
}
