// Author: Lutong.li
package tapm_mysql

import (
	"context"
	"database/sql/driver"
	"errors"
)

// Hooks defines lifecycle callbacks around SQL execution.
// Hooks 定义 SQL 执行前后的生命周期回调。
type Hooks struct {
	// Before runs before every operation (Query and Exec).
	// Before 在所有操作（Query 和 Exec）执行前调用。
	Before func(ctx context.Context, query string, args ...any) (context.Context, error)

	// After runs after a successful execution.
	// After 在成功执行后调用。
	After func(ctx context.Context, query string, args ...any) (context.Context, error)

	// OnError runs when execution fails. The err argument is the real driver error.
	// OnError 在执行失败时调用，err 是底层驱动的真实错误。
	OnError func(ctx context.Context, query string, err error, args ...any) error
}

type Driver struct {
	driver.Driver
	Hooks Hooks
}

type Conn struct {
	driver.Conn
	hooks Hooks
}

type Stmt struct {
	driver.Stmt
	hooks Hooks
	query string
}

// Compile-time interface assertions.
// 编译期接口断言。
var (
	_ driver.Driver             = (*Driver)(nil)
	_ driver.Conn               = (*Conn)(nil)
	_ driver.ConnBeginTx        = (*Conn)(nil)
	_ driver.ConnPrepareContext = (*Conn)(nil)
	_ driver.ExecerContext      = (*Conn)(nil)
	_ driver.QueryerContext     = (*Conn)(nil)
	_ driver.StmtExecContext    = (*Stmt)(nil)
	_ driver.StmtQueryContext   = (*Stmt)(nil)
)

// handleErr centralizes ErrSkip handling.
// ErrSkip is passed through without triggering OnError; other errors trigger OnError.
// handleErr 统一处理 ErrSkip。
// ErrSkip 原样透传，不触发 OnError；其他错误触发 OnError。
func handleErr(ctx context.Context, hooks Hooks, query string, err error, args ...any) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, driver.ErrSkip) {
		return err
	}
	if hooks.OnError != nil {
		_ = hooks.OnError(ctx, query, err, args...)
	}
	return err
}
func (s *Stmt) QueryContext(ctx context.Context, args []driver.NamedValue) (driver.Rows, error) {
	stmt, ok := s.Stmt.(driver.StmtQueryContext)
	if !ok {
		return nil, errors.New("driver does not implement StmtQueryContext")
	}

	argsList := ToInterfaceArray(args)

	// Before hook: may mutate ctx or abort the call.
	// Before 钩子：可修改 ctx 或中止调用。
	ctx, err := s.hooks.Before(ctx, s.query, argsList...)
	if err != nil {
		return nil, err
	}

	rows, err := stmt.QueryContext(ctx, args)
	if err := handleErr(ctx, s.hooks, s.query, err, argsList...); err != nil {
		return nil, err
	}

	// After hook: runs only on success; close rows if the hook fails.
	// After 钩子：仅在成功时调用；钩子失败时关闭 rows 避免连接泄漏。
	if s.hooks.After != nil {
		if _, err := s.hooks.After(ctx, s.query, argsList...); err != nil {
			_ = rows.Close()
			return nil, err
		}
	}
	return rows, nil
}

func (s *Stmt) ExecContext(ctx context.Context, args []driver.NamedValue) (driver.Result, error) {
	stmt, ok := s.Stmt.(driver.StmtExecContext)
	if !ok {
		return nil, errors.New("driver does not implement StmtExecContext")
	}

	argsList := ToInterfaceArray(args)

	ctx, err := s.hooks.Before(ctx, s.query, argsList...)
	if err != nil {
		return nil, err
	}

	res, err := stmt.ExecContext(ctx, args)
	if err := handleErr(ctx, s.hooks, s.query, err, argsList...); err != nil {
		return nil, err
	}

	if s.hooks.After != nil {
		if _, err := s.hooks.After(ctx, s.query, argsList...); err != nil {
			return res, err
		}
	}
	return res, nil
}

func (c *Conn) PrepareContext(ctx context.Context, query string) (driver.Stmt, error) {
	var stmt driver.Stmt
	var err error

	if pc, ok := c.Conn.(driver.ConnPrepareContext); ok {
		stmt, err = pc.PrepareContext(ctx, query)
	} else {
		stmt, err = c.Conn.Prepare(query)
	}

	if errors.Is(err, driver.ErrSkip) {
		return nil, err
	}
	if err != nil {
		return nil, err
	}

	return &Stmt{
		Stmt:  stmt,
		hooks: c.hooks,
		query: query,
	}, nil
}

func (c *Conn) ExecContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Result, error) {
	execer, ok := c.Conn.(driver.ExecerContext)
	if !ok {
		return nil, errors.New("driver does not implement ExecerContext")
	}

	argsList := ToInterfaceArray(args)

	ctx, err := c.hooks.Before(ctx, query, argsList...)
	if err != nil {
		return nil, err
	}

	res, err := execer.ExecContext(ctx, query, args)
	if err := handleErr(ctx, c.hooks, query, err, argsList...); err != nil {
		return nil, err
	}

	if c.hooks.After != nil {
		if _, err := c.hooks.After(ctx, query, argsList...); err != nil {
			return res, err
		}
	}
	return res, nil
}

func (c *Conn) QueryContext(ctx context.Context, query string, args []driver.NamedValue) (driver.Rows, error) {
	queryer, ok := c.Conn.(driver.QueryerContext)
	if !ok {
		return nil, errors.New("driver does not implement QueryerContext")
	}

	argsList := ToInterfaceArray(args)

	ctx, err := c.hooks.Before(ctx, query, argsList...)
	if err != nil {
		return nil, err
	}

	rows, err := queryer.QueryContext(ctx, query, args)
	if err := handleErr(ctx, c.hooks, query, err, argsList...); err != nil {
		return nil, err
	}

	if c.hooks.After != nil {
		if _, err := c.hooks.After(ctx, query, argsList...); err != nil {
			_ = rows.Close()
			return nil, err
		}
	}
	return rows, nil
}

func (drv *Driver) Open(name string) (driver.Conn, error) {
	conn, err := drv.Driver.Open(name)
	if err != nil {
		return nil, err
	}

	return &Conn{
		Conn:  conn,
		hooks: drv.Hooks,
	}, nil
}
