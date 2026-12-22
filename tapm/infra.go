// Author: Lutong.li
package tapm

import (
	"context"
	"database/sql"

	_ "github.com/go-sql-driver/mysql"
	"github.com/redis/go-redis/v9"
)

type infra struct {
	Db  *sql.DB
	Rdb *redis.Client
}

type InfraOption func(i *infra)

// init mysql
func InfraDbOption(addr string) InfraOption {
	return func(i *infra) {
		db, err := sql.Open("mysql", addr)
		if err != nil {
			panic(err)
		}
		i.Db = db
	}
}

// init redis
func InfraRedisOption(addr string) InfraOption {
	return func(i *infra) {
		rdb := redis.NewClient(&redis.Options{
			Addr: addr,
		})
		res, err := rdb.Ping(context.Background()).Result()
		if err != nil {
			panic(err)
		}
		if res != "PONG" {
			panic("redis is not PONG")
		}
		i.Rdb = rdb
	}
}

func (i *infra) Init(opts ...InfraOption) {
	for _, opt := range opts {
		opt(i)
	}
}

var Infra = &infra{}
