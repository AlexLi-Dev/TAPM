// Author: Lutong.li
package tapm_mysql

import (
	"context"
	"database/sql/driver"
	"errors"
	"fmt"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// DriverTx wraps a driver.Tx with timing and tracing.
// DriverTx 包装 driver.Tx，记录事务耗时和链路信息。
type DriverTx struct {
	driver.Tx
	start time.Time
	ctx   context.Context
}

// BeginTx starts a transaction and records the start time.
// BeginTx 开启事务并记录开始时间。
func (c *Conn) BeginTx(ctx context.Context, opts driver.TxOptions) (driver.Tx, error) {
	ciCtx, ok := c.Conn.(driver.ConnBeginTx)
	if !ok {
		return nil, errors.New("driver does not implement driver.ConnBeginTx")
	}

	tx, err := ciCtx.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}

	return &DriverTx{
		Tx:    tx,
		start: time.Now(),
		ctx:   ctx,
	}, nil
}

// finish records transaction cost, marks long transactions, and records errors.
// finish 记录事务耗时、标记长事务、记录错误。
func (d *DriverTx) finish(err error) error {
	cost := time.Since(d.start).Milliseconds()
	span := trace.SpanFromContext(d.ctx)

	span.SetAttributes(attribute.Int64("tx.cost_ms", cost))
	if cost >= 3000 {
		span.SetAttributes(attribute.Bool("tapm_LongTX", true))
	}

	if err != nil {
		span.RecordError(err, trace.WithStackTrace(true))
		span.SetStatus(codes.Error, err.Error())
	}
	return err
}

// Commit commits the transaction and records its cost.
// Commit 提交事务并记录耗时。
func (d *DriverTx) Commit() error {
	return d.finish(d.Tx.Commit())
}

// Rollback rolls back the transaction and records its cost.
// Rollback 回滚事务并记录耗时。
func (d *DriverTx) Rollback() error {
	fmt.Println("DriverTx.Rollback called")
	return d.finish(d.Tx.Rollback())
}
