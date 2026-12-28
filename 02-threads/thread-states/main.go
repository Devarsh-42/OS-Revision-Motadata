// Thread scheduling: a busy thread is Running, a blocked thread is Sleeping.
package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
)

var stop atomic.Bool

func main() {
	var wg sync.WaitGroup
	busy := make(chan int)
	blocked := make(chan int)

	// CPU-bound: never gives up the CPU by itself.
	wg.Go(func() {
		runtime.LockOSThread()
		busy <- syscall.Gettid()
		for !stop.Load() {
		}
	})

	// I/O-like: keeps blocking in the kernel.
	wg.Go(func() {
		runtime.LockOSThread()
		blocked <- syscall.Gettid()
		pause := syscall.NsecToTimespec((10 * time.Millisecond).Nanoseconds())
		for !stop.Load() {
			// A real system call. time.Sleep would not block the thread itself.
			syscall.Nanosleep(&pause, nil)
		}
	})

	busyTID, blockedTID := <-busy, <-blocked
	time.Sleep(time.Second)

	show("busy", busyTID)
	show("blocked", blockedTID)

	stop.Store(true)
	wg.Wait()
}

// show prints the thread's state and context switch counts as the kernel sees them.
func show(name string, tid int) {
	data, err := os.ReadFile(fmt.Sprintf("/proc/self/task/%d/status", tid))
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%s thread (TID=%d)\n", name, tid)
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, "State:") || strings.Contains(line, "ctxt_switches") {
			fmt.Println("  " + line)
		}
	}
}
