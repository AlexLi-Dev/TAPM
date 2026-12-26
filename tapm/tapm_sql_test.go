// Author: Lutong.li
package tapm

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/require"
	"go.opentelemetry.io/otel"
)
import "github.com/AlexLi-Dev/tapm/tapm_mysql"

func TestTapmSql(t *testing.T) {
	testDriver := &tapm_mysql.Driver{
		Driver: mysql.MySQLDriver{},
		Hooks: tapm_mysql.Hooks{
			Before: func(ctx context.Context, query string, args ...any) (context.Context, error) {
				fmt.Println("before query: ", query, args)
				return ctx, nil
			},
			After: func(ctx context.Context, query string, args ...any) (context.Context, error) {
				fmt.Println("after query: ", query, args)
				return ctx, nil
			},
			OnError: func(ctx context.Context, query string, err error, args ...any) error {
				fmt.Println("on query error: ", query, args, err)
				return nil
			},
		},
	}

	// register driver
	// 注册驱动
	sql.Register("test-tapm-driver", testDriver)

	// open conn
	// 建立连接
	dsndata := "webook:123456@tcp(127.0.0.1:13306)/webook?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := sql.Open("test-tapm-driver", dsndata)
	require.NoError(t, err)
	defer db.Close()

	rows, err := db.Query("select * from t_sku where id = ? ", 1)

	// 测试onerr的语句
	//rows, err := db.Query("SELECT * FROM t_not_exist where id = ?", 22)

	require.NoError(t, err)
	defer rows.Close()

	var shop1 shop

	for rows.Next() {
		if err := rows.Scan(
			&shop1.id,
			&shop1.name,
			&shop1.price,
			&shop1.ctime,
			&shop1.utime,
			&shop1.num,
		); err != nil {
			t.Fatal(err)
		}
		fmt.Println(shop1)

	}
	require.NoError(t, rows.Err())
}

type shop struct {
	id           int64
	name         string
	price        int32
	ctime, utime time.Time
	num          int32
}

func (s shop) String() string {
	return fmt.Sprintf("id=%d name=%s price=%d num=%d ctime=%s utime=%s",
		s.id, s.name, s.price, s.num,
		s.ctime.Format("2006-01-02 15:04:05"),
		s.utime.Format("2006-01-02 15:04:05"),
	)
}

func TestTraceDriver(t *testing.T) {
	Infra.Init(InfraDbOption("webook:123456@tcp(127.0.0.1:13306)/webook"),
		InfraEnableApm("127.0.0.1:54317"))
	//Infra.Db.Query("select *,sleep(1) from t_sku where id = ? limit ? ", 1, 1)
	rows, err := Infra.Db.Query("select *, sleep(1) from t_sku where id = ? limit ?", 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	for rows.Next() {
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	Endpoint.Close() // 关闭服务主要是为了otlp中缓存数据要flush出去

}

func TestTraceDriverTX(t *testing.T) {
	t.Setenv("OTEL_SERVICE_NAME", "test-service")
	Infra.Init(InfraDbOption("webook:123456@tcp(127.0.0.1:13306)/webook"),
		InfraEnableApm("127.0.0.1:54317"))
	//Infra.Db.Query("select *,sleep(1) from t_sku where id = ? limit ? ", 1, 1)
	ctx, span := otel.Tracer("sku_service").Start(context.Background(), "tx-test")
	defer span.End()

	tx, err := Infra.Db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelDefault})
	require.NoError(t, err)
	_, _ = Infra.Db.Query("select *, sleep(1) from t_sku where id = ? limit ?", 1, 1)

	time.Sleep(10 * time.Second)
	require.NoError(t, tx.Rollback())

	Endpoint.Close() // 关闭服务主要是为了otlp中缓存数据要flush出去
}

func TestTraceDriverTX1(t *testing.T) {
	t.Setenv("OTEL_SERVICE_NAME", "test-service")

	Infra.Init(
		InfraDbOption("webook:123456@tcp(127.0.0.1:13306)/webook"),
		InfraEnableApm("127.0.0.1:54317"),
	)
	defer Endpoint.Close()

	ctx, span := otel.Tracer("sku_service").Start(context.Background(), "tx-test")

	tx, err := Infra.Db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelDefault})
	require.NoError(t, err)

	time.Sleep(5 * time.Second)
	require.NoError(t, tx.Rollback())

	span.End() // 先结束 Span
}
