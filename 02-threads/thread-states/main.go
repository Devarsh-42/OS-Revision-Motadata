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

// A flag that both threads check, safe to read and write from any thread.
var stop atomic.Bool

func main() {
	// A WaitGroup lets main wait for the goroutines to finish.
	var wg sync.WaitGroup
	// Each thread sends its thread ID back on one of these channels.
	busy := make(chan int)
	blocked := make(chan int)

	// CPU-bound: never gives up the CPU by itself.
	wg.Go(func() {
		runtime.LockOSThread()
		busy <- syscall.Gettid()
		// Spin and do nothing, which keeps one CPU fully busy.
		for !stop.Load() {
		}
	})

	// I/O-like: keeps blocking in the kernel.
	wg.Go(func() {
		runtime.LockOSThread()
		blocked <- syscall.Gettid()
		// 10 milliseconds, in the form the kernel expects.
		pause := syscall.NsecToTimespec((10 * time.Millisecond).Nanoseconds())
		for !stop.Load() {
			// A real system call. time.Sleep would not block the thread itself.
			syscall.Nanosleep(&pause, nil)
		}
	})

	busyTID, blockedTID := <-busy, <-blocked
	// Let both threads run for a second before looking at them.
	time.Sleep(time.Second)

	show("busy", busyTID)
	show("blocked", blockedTID)

	// Ask both threads to finish.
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
