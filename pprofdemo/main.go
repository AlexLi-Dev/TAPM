// Author: Lutong.li
package main

import (
	"fmt"
	"log"
	"os"
	"os/signal"
	"runtime"
	"runtime/pprof"
	"sync"
	"syscall"
	"time"

	"github.com/pkg/profile"
)

func main() {

	runtime.SetMutexProfileFraction(1) // 1表示对持有锁的事件进行采样
	pprof.StartCPUProfile()
	//runtime.SetBlockProfileRate(1) //1表示始终对阻塞事件进行采样，0表示关闭阻塞时间采样
	p := profile.Start(profile.CPUProfile, profile.MemProfile, profile.BlockProfile, profile.MutexProfile,
		profile.ProfilePath("profile"),
		profile.NoShutdownHook,
	)
	defer p.Stop()
	go busyCpu()
	go AllocMem()

	Mutex := &sync.Mutex{}
	Mutex.Lock()
	go mockBlock1(Mutex)
	go mockBlock2(Mutex)
	time.Sleep(time.Second * 2)
	Mutex.Unlock()
	c := make(chan os.Signal, 1)
	signal.Notify(c, os.Interrupt, syscall.SIGTERM, syscall.SIGINT)
	defer signal.Stop(c)
	<-c
}

func busyCpu() {
	i := uint(10000000)
	for {
		log.Println("sum number: ", i, Add(i, i+1))
	}
}

func Add(i uint, j uint) uint {
	return i + j
}

func AllocMem() {
	buf := make([]byte, 0)
	mb := 1024 * 1024
	for i := 1; i <= 100; i++ {
		buf = append(buf, make([]byte, mb)...)
		log.Println("total allocated memory", len(buf))
		time.Sleep(time.Millisecond)
	}
}

func mockBlock1(l *sync.Mutex) {
	l.Lock()
	defer l.Unlock()
	fmt.Println("获取锁1")
}

func mockBlock2(l *sync.Mutex) {
	l.Lock()
	defer l.Unlock()
	fmt.Println("获取锁2")
}
