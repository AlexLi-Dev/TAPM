// Author: Lutong.li
package tapm

import (
	"context"
	"database/sql"

	"github.com/AlexLi-Dev/tapm/tapm_mysql"
	"github.com/AlexLi-Dev/tapm/tapm_redis"
	"github.com/go-sql-driver/mysql"
	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

type infra struct {
	Db  *sql.DB
	Rdb *redis.Client
}

type InfraOption func(i *infra)

func InfraDbOption(addr string) InfraOption {
	return func(i *infra) {
		sql.Register("tapm_mysql", tapm_mysql.Wrap(&mysql.MySQLDriver{}))
		//db, err := sql.Open("mysql", addr)
		db, err := sql.Open("tapm_mysql", addr)
		if err != nil {
			panic(err)
		}
		i.Db = db
	}
}

func InfraRedisOption(addr string) InfraOption {
	return func(i *infra) {
		rdb := redis.NewClient(&redis.Options{Addr: addr, DB: 0})
		res, err := rdb.Ping(context.Background()).Result()
		if err != nil {
			panic(err)
		}
		if res != "PONG" {
			panic("redis is not PONG")
		}
		rdb.AddHook(&tapm_redis.RedisHook{})
		i.Rdb = rdb
	}
}

func (i *infra) Init(opts ...InfraOption) {
	for _, opt := range opts {
		opt(i)
	}
}

// Close 实现 closer 接口
func (i *infra) Close() {
	if i.Db != nil {
		_ = i.Db.Close()
	}
	if i.Rdb != nil {
		_ = i.Rdb.Close()
	}
}

func InfraEnableApm(endpoint string) InfraOption {
	return func(i *infra) {
		//"http://localhost:9411/api/v2/spans"
		Otel.Init(endpoint)

	}
}

var Infra = &infra{}
