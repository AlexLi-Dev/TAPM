// Author: Lutong.li
package main

import (
	"fmt"
	"testing"
	"time"

	"github.com/pkg/profile"
)

func TestThead(t *testing.T) {
	go mockGo()
	go mockGo()
	p := profile.Start(profile.GoroutineProfile,
		profile.ProfilePath("profile"),
		profile.NoShutdownHook,
	)
	defer p.Stop()
}

func mockGo() {
	time.Sleep(time.Second * 3)
	fmt.Println("mockGo")
}
