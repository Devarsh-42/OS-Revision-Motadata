// Threads of one process share a PID, but each has its own thread ID (TID).
package main

import (
	"fmt"
	"log"
	"os"
	"runtime"
	"sync"
	"syscall"
)

func main() {
	const n = 4
	// WaitGroups count threads: "ready" for started, "done" for finished.
	var ready, done sync.WaitGroup
	// Closing this channel later lets all the threads exit together.
	release := make(chan struct{})

	fmt.Printf("main: PID=%d\n", os.Getpid())

	ready.Add(n)
	for i := 1; i <= n; i++ {
		done.Go(func() {
			runtime.LockOSThread() // this worker gets a kernel thread to itself
			fmt.Printf("thread %d: PID=%d TID=%d\n", i, os.Getpid(), syscall.Gettid())
			ready.Done()
			<-release // stay alive so the kernel can be asked about us
		})
	}
	// Wait until all threads have started.
	ready.Wait()

	// The kernel lists every thread of this process here.
	tasks, err := os.ReadDir("/proc/self/task")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("\n/proc/self/task has %d threads:", len(tasks))
	for _, t := range tasks {
		fmt.Print(" ", t.Name())
	}
	fmt.Println("\n(the extra ones belong to the Go runtime)")

	close(release)
	// Wait until all threads have finished.
	done.Wait()
}
