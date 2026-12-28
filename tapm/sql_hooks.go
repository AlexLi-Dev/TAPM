// Author: Lutong.li
package tapm

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	driver2 "database/sql/driver"

	"github.com/go-sql-driver/mysql"
	"github.com/xwb1989/sqlparser"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const (
	mysqlTracerName = "github.com/TAPM/tapm/tapm_mysql"
	ctxKeyBeginTime = "begin"
)

func truncate(query string) string {
	if len(query) > 1024 {
		return query[:1024]
	}
	return query
}

// todo 采用builder模式进行改造
func Wrap(driver driver.Driver, connecctUrl string) driver.Driver {
	dnsConf, err := mysql.ParseDSN(connecctUrl)
	if err != nil {
		panic(err)
	}
	tracer := otel.Tracer(mysqlTracerName)
	return &Driver{
		Driver: driver,
		Hooks: Hooks{
			//Before: func(ctx context.Context, query string, args ...any) (context.Context, error) {
			//	ctx = context.WithValue(ctx, ctxKeyBeginTime, time.Now())
			//	if ctx, span := tracer.Start(ctx, "sqltrace"); span != nil {
			//		span.SetAttributes(
			//			attribute.String("sql", truncate(query)),
			//			attribute.String("params", truncate(fmt.Sprint("%v", args))),
			//		)
			//		defer span.End()
			//		return ctx, nil
			//	}
			//	return ctx, nil
			//},
			Before: func(ctx context.Context, query string, args ...any) (context.Context, error) {
				ctx = context.WithValue(ctx, ctxKeyBeginTime, time.Now())
				ctx, span := tracer.Start(ctx, "sqltrace")
				span.SetAttributes(
					attribute.String("sql", truncate(query)),
					attribute.String("params", truncate(fmt.Sprintf("%v", args))),
				)
				// 不在这里 End，留给 After/OnError
				return ctx, nil
			},
			After: func(ctx context.Context, query string, args ...any) (context.Context, error) {

				span := trace.SpanFromContext(ctx)
				table, op, err, mutiltable := SqlParse.parseTable(query)
				if !mutiltable && err == nil {
					LibraryCounter.WithLabelValues(TypeMysql, sqlparser.StmtType(op), table, dnsConf.DBName+"."+dnsConf.Addr).Inc()
				}
				defer span.End()

				begin, ok := ctx.Value(ctxKeyBeginTime).(time.Time)
				if !ok {
					return ctx, nil
				}

				elapsed := time.Since(begin)
				elapsedMs := float64(elapsed) / float64(time.Millisecond)
				span.SetAttributes(attribute.Float64("elapsed_ms", elapsedMs))
				if elapsedMs > 1000 {
					span.SetAttributes(attribute.Bool("tapm_sql_slow", true))
				}
				return ctx, nil
			},
			OnError: func(ctx context.Context, query string, err error, args ...any) error {
				span := trace.SpanFromContext(ctx)
				defer span.End()

				if errors.Is(err, driver2.ErrSkip) {
					// ErrSkip is a control signal, not a real failure.
					// ErrSkip 是控制信号，不是真实失败。
					span.SetAttributes(attribute.Bool("errskip", true),
						attribute.Bool("drop", true))
					span.SetStatus(codes.Unset, "driver ErrSkip")
					return err
				}

				// Real failure.
				// 真实失败。
				span.SetAttributes(attribute.Bool("error", true))
				span.RecordError(err, trace.WithStackTrace(true))
				span.SetStatus(codes.Error, err.Error())
				return err
			},
		},
	}
}
