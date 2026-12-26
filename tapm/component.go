// Author: Lutong.li
package tapm

import (
	"os"
	"os/signal"
	"syscall"
)

type starer interface {
	Start()
}

type closer interface {
	Close()
}

var (
	globalStart  = make([]starer, 0)
	globalCloser = make([]closer, 0)
)

type endpoint struct {
	stop chan int
}

var Endpoint = &endpoint{make(chan int)}

func (e *endpoint) Start() {
	for _, ep := range globalStart {
		ep.Start()
	}
	go func() {
		// todo 监听服务的结束
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
		<-quit
		e.Shutdown()
	}()
	<-e.stop
}

func (e *endpoint) Shutdown() {
	for _, ep := range globalCloser {
		ep.Close()
	}
	e.stop <- 1
}

func (e *endpoint) Close() {
	for _, ep := range globalCloser {
		ep.Close()
	}
}
