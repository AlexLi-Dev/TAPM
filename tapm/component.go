// Author: Lutong.li
package tapm

import (
	"fmt"
	"os"
	"os/signal"
	"sync"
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
	once sync.Once
}

var Endpoint = &endpoint{stop: make(chan int)}

func (e *endpoint) Start() {
	for _, ep := range globalStart {
		ep.Start()
	}
	go func() {
		quit := make(chan os.Signal, 1)
		signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)
		<-quit
		e.Shutdown()
	}()
	<-e.stop
}

func (e *endpoint) Shutdown() {
	e.once.Do(func() {
		fmt.Println("shutting down, closers:", len(globalCloser))
		// 逆序关闭：先关 HTTP/gRPC，再关 OTel，最后关 Infra
		for i := len(globalCloser) - 1; i >= 0; i-- {
			globalCloser[i].Close()
		}
		close(e.stop)
	})
}

func (e *endpoint) Close() {
	e.Shutdown()
}
